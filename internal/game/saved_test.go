package game

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/nicholasjackson/tcgreplay/internal/cards"
	"github.com/nicholasjackson/tcgreplay/internal/cards/cardstest"
	"github.com/nicholasjackson/tcgreplay/internal/names"
	"github.com/nicholasjackson/tcgreplay/internal/state"
	"github.com/nicholasjackson/tcgreplay/internal/store"
)

// corpusLogs lists the corpus battle logs, skipping the test without them.
func corpusLogs(t *testing.T) []string {
	t.Helper()
	logs, _ := filepath.Glob("../../testdata/logs/*.txt")
	if len(logs) == 0 {
		t.Skip("no test corpus")
	}
	return logs
}

// importCorpus imports one battle log with the corpus deck into a fresh
// manager.
func importCorpus(t *testing.T, logText, deckText, oppDeck string) *ImportResult {
	t.Helper()
	res, err := NewManager(t.TempDir(), nil).Import(context.Background(), ImportRequest{Log: logText, Deck: deckText, OppDeck: oppDeck})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// saveAndOpen saves g, writes the file, reads it back and opens it in a
// fresh manager, checking the opened game is that manager's current one.
func saveAndOpen(t *testing.T, g *Game, owner state.Seat) (SavedGame, []byte, *Game) {
	t.Helper()
	sg, err := g.Saved(owner, nil)
	if err != nil {
		t.Fatalf("saving: %v", err)
	}
	file, got := writeAndOpen(t, sg)
	return sg, file, got
}

// writeAndOpen encodes sg, parses the file and opens it in a fresh manager.
func writeAndOpen(t *testing.T, sg SavedGame) ([]byte, *Game) {
	t.Helper()
	file, err := sg.JSON()
	if err != nil {
		t.Fatalf("encoding: %v", err)
	}
	parsed, err := ParseSaved(file)
	if err != nil {
		t.Fatalf("parsing the saved file: %v", err)
	}
	m := NewManager(t.TempDir(), nil)
	got, err := m.Open(parsed)
	if err != nil {
		t.Fatalf("opening: %v", err)
	}
	if cur, err := m.Current(); err != nil || cur != got {
		t.Fatalf("opened game is not current (%v)", err)
	}
	return file, got
}

// practise adds two practice lines off main to an imported game, plays
// draws on each (one repeating main's draws), and puts a plain note and
// a finding on main and on each line. It leaves the "like" line current
// and returns its name and the event it starts from.
func practise(t *testing.T, g *Game) (like string, from int) {
	t.Helper()
	path, err := g.log.PathTo(g.log.Branches()[store.MainBranch])
	if err != nil {
		t.Fatal(err)
	}
	mid := path[len(path)/2].ID
	// The like line starts just before one of p1's turn-start draws, so
	// its draw repeats main's.
	from = mid
	for i, e := range path {
		if e.Type == state.EvTurn && e.Seat == state.P1 && i+1 < len(path) && isDraw(path[i+1], state.P1) {
			from = e.ID
			break
		}
	}

	if err := g.Annotate(path[2].ID, "claude", "A plain note on the real game", nil); err != nil {
		t.Fatal(err)
	}
	if err := g.Annotate(path[3].ID, "claude", "Benched too few Pokémon", validFinding()); err != nil {
		t.Fatal(err)
	}

	practice, err := g.JumpTo(mid, "practice")
	if err != nil {
		t.Fatal(err)
	}
	if practice != "practice" {
		t.Fatalf("practice branch named %q", practice)
	}
	if _, err := g.Draw(state.P1, state.ActorHuman, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Shuffle(state.P1, state.ActorHuman, state.P1); err != nil {
		t.Fatal(err)
	}
	if err := g.Annotate(g.Head(), "claude", "A note on the practice line", nil); err != nil {
		t.Fatal(err)
	}

	if like, err = g.JumpTo(from, "like"); err != nil {
		t.Fatal(err)
	}
	if err := g.SetDrawsLikeMain(true); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Draw(state.P1, state.ActorHuman, 1); err != nil {
		t.Fatal(err)
	}
	if err := g.Annotate(g.Head(), "claude", "Drew the same card again", validFinding()); err != nil {
		t.Fatal(err)
	}
	return like, from
}

// scrubText is what the opponent's name opp becomes in free text, keeping
// the owner's name me.
func scrubText(s, me, opp string) string {
	if opp == "" {
		return s
	}
	rs := []names.Replacement{{Name: opp, With: OpponentName}}
	if me != "" && me != opp {
		rs = append(rs, names.Replacement{Name: me, With: me})
	}
	return names.Replace(s, rs)
}

// normProfile decodes an opponent profile with its opponent field set to
// OpponentName when it was opp.
func normProfile(t *testing.T, raw json.RawMessage, opp string) any {
	t.Helper()
	if len(raw) == 0 {
		return nil
	}
	var p map[string]any
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatalf("profile: %v", err)
	}
	if opp != "" && p["opponent"] == opp {
		p["opponent"] = OpponentName
	}
	return p
}

// sameEvent checks a restored event is the original, but for the
// opponent's name opp in the setup names and the opponent profiles.
func sameEvent(t *testing.T, want, got state.Event, opp string) {
	t.Helper()
	wp, gp := want.Payload, got.Payload
	want.Payload, got.Payload = nil, nil
	if !reflect.DeepEqual(want, got) {
		t.Fatalf("event differs:\n  %+v\n  restored %+v", want, got)
	}
	if bytes.Equal(wp, gp) {
		return
	}
	if opp == "" {
		t.Fatalf("event %d payload differs:\n  %s\n  restored %s", want.ID, wp, gp)
	}
	switch want.Type {
	case state.EvSetup:
		var w, g state.SetupPayload
		if err := json.Unmarshal(wp, &w); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(gp, &g); err != nil {
			t.Fatal(err)
		}
		for seat, n := range w.Names {
			if n == opp {
				w.Names[seat] = OpponentName
			}
		}
		if !reflect.DeepEqual(normProfile(t, w.Profile, opp), normProfile(t, g.Profile, opp)) {
			t.Fatalf("setup event %d profile differs beyond the name:\n  %s\n  restored %s", want.ID, w.Profile, g.Profile)
		}
		w.Profile, g.Profile = nil, nil
		if !reflect.DeepEqual(w, g) {
			t.Fatalf("setup event %d differs beyond the name", want.ID)
		}
	case state.EvAssume:
		var w, g state.AssumePayload
		if err := json.Unmarshal(wp, &w); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(gp, &g); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(normProfile(t, w.Profile, opp), normProfile(t, g.Profile, opp)) {
			t.Fatalf("assume event %d profile differs beyond the name:\n  %s\n  restored %s", want.ID, w.Profile, g.Profile)
		}
		if !reflect.DeepEqual(w.Cards, g.Cards) {
			t.Fatalf("assume event %d cards differ", want.ID)
		}
	default:
		t.Fatalf("%s event %d payload differs:\n  %s\n  restored %s", want.Type, want.ID, wp, gp)
	}
}

// normState is st with p2's name opp replaced by OpponentName, as its
// side's name and in the text of lingering effects.
func normState(st *state.State, opp string) *state.State {
	if opp == "" {
		return st
	}
	me := ""
	if s := st.Sides[state.P1]; s != nil {
		me = s.Name
	}
	if s := st.Sides[state.P2]; s != nil && s.Name == opp {
		s.Name = OpponentName
	}
	for i := range st.Effects {
		st.Effects[i].Text = scrubText(st.Effects[i].Text, me, opp)
	}
	return st
}

// sameRestored checks got, opened from want's saved file, is want with the
// opponent's name opp replaced (opp "" for no replacement): the same
// events, moves, branches and heads, current branch, notes and findings,
// branches repeating main's draws, mode and import record; and, on every
// branch, the same moves and the same boards. It leaves both games on
// their current branch.
func sameRestored(t *testing.T, want, got *Game, me, opp string) {
	t.Helper()
	ws, gs := want.log.Snapshot(), got.log.Snapshot()

	if want.Mode() != got.Mode() {
		t.Errorf("mode %s, restored %s", want.Mode(), got.Mode())
	}
	if !reflect.DeepEqual(ws.Branches, gs.Branches) {
		t.Errorf("branches %v, restored %v", ws.Branches, gs.Branches)
	}
	if ws.Current != gs.Current {
		t.Errorf("current branch %q, restored %q", ws.Current, gs.Current)
	}
	if !reflect.DeepEqual(want.likeMain, got.likeMain) {
		t.Errorf("branches repeating main's draws %v, restored %v", want.likeMain, got.likeMain)
	}
	if ws.Header.Source != gs.Header.Source || !ws.Header.Created.Equal(gs.Header.Created) || ws.Header.Schema != gs.Header.Schema {
		t.Errorf("header %+v, restored %+v", ws.Header, gs.Header)
	}
	if got.ID != gs.Header.Game {
		t.Errorf("game id %q, header %q", got.ID, gs.Header.Game)
	}

	// Events.
	if len(ws.Events) != len(gs.Events) {
		t.Fatalf("%d events, restored %d", len(ws.Events), len(gs.Events))
	}
	for i := range ws.Events {
		sameEvent(t, ws.Events[i], gs.Events[i], opp)
	}

	// Actions: labels differ by the name only.
	if len(ws.Actions) != len(gs.Actions) {
		t.Fatalf("%d actions, restored %d", len(ws.Actions), len(gs.Actions))
	}
	for i := range ws.Actions {
		w, g := ws.Actions[i], gs.Actions[i]
		wl, gl := w.Label, g.Label
		w.Label, g.Label = "", ""
		if w != g {
			t.Errorf("action differs:\n  %+v\n  restored %+v", ws.Actions[i], gs.Actions[i])
		}
		if wl == gl {
			continue
		}
		if opp == "" || !strings.Contains(wl, opp) {
			t.Errorf("action %s label %q, restored %q", w.ID, wl, gl)
		} else if strings.HasSuffix(wl, "…") {
			if strings.Contains(gl, opp) {
				t.Errorf("action %s label %q still names the opponent", w.ID, gl)
			}
		} else if want := scrubText(wl, me, opp); gl != want {
			t.Errorf("action %s label %q, want %q", w.ID, gl, want)
		}
	}

	// Notes and findings.
	if len(ws.Annotations) != len(gs.Annotations) {
		t.Fatalf("%d notes, restored %d", len(ws.Annotations), len(gs.Annotations))
	}
	for i := range ws.Annotations {
		w, g := ws.Annotations[i], gs.Annotations[i]
		if w.Event != g.Event || w.Author != g.Author || !w.Time.Equal(g.Time) || g.Text != scrubText(w.Text, me, opp) {
			t.Errorf("note differs:\n  %+v\n  restored %+v", w, g)
		}
		if (w.Finding == nil) != (g.Finding == nil) {
			t.Errorf("note on event %d: finding %v, restored %v", w.Event, w.Finding, g.Finding)
			continue
		}
		if w.Finding != nil {
			f := *w.Finding
			f.What, f.Better, f.Principle = scrubText(f.What, me, opp), scrubText(f.Better, me, opp), scrubText(f.Principle, me, opp)
			if f != *g.Finding {
				t.Errorf("finding on event %d:\n  %+v\n  restored %+v", w.Event, f, *g.Finding)
			}
		}
	}

	// The import record: the same game, sealed again.
	wr, wok := want.Record()
	gr, gok := got.Record()
	if wok != gok {
		t.Fatalf("record present %v, restored %v", wok, gok)
	}
	if wok {
		if gr.Check != gr.sum() {
			t.Error("restored record's check does not match")
		}
		if parsed, ok, err := ParseRecord(gr.JSON()); err != nil || !ok || parsed != gr {
			t.Errorf("restored record does not verify: ok %v, %v", ok, err)
		}
		if gr.Version != wr.Version || gr.Me != wr.Me || gr.Seed != wr.Seed || gr.Deck != wr.Deck || gr.OppDeck != wr.OppDeck {
			t.Errorf("record differs:\n  %+v\n  restored %+v", wr, gr)
		}
		if gr.Log != scrubText(wr.Log, me, opp) {
			t.Error("restored record's log differs beyond the name")
		}
	}

	// Every branch: the same moves and boards.
	cur := ws.Current
	for name := range ws.Branches {
		if err := want.Checkout(name); err != nil {
			t.Fatal(err)
		}
		if err := got.Checkout(name); err != nil {
			t.Fatalf("restored game has no branch %q: %v", name, err)
		}
		wp, err := want.log.PathTo(want.log.Head())
		if err != nil {
			t.Fatal(err)
		}
		gp, err := got.log.PathTo(got.log.Head())
		if err != nil {
			t.Fatal(err)
		}
		if len(wp) != len(gp) {
			t.Fatalf("branch %s: %d events, restored %d", name, len(wp), len(gp))
		}
		for i := range wp {
			sameEvent(t, wp[i], gp[i], opp)
		}
		if w, g := normState(want.State(), opp), got.State(); !reflect.DeepEqual(w, g) {
			t.Errorf("branch %s: board differs after opening", name)
		}
	}
	if err := want.Checkout(cur); err != nil {
		t.Fatal(err)
	}
	if err := got.Checkout(cur); err != nil {
		t.Fatal(err)
	}
}

// TestSavedRoundTripCorpus: every corpus game, with and without an assumed
// opponent list, with practice lines, notes and findings, opens from its
// saved file to the same moves and boards on every line, and keeps its id
// when saved again.
func TestSavedRoundTripCorpus(t *testing.T) {
	deckText := corpusDeck(t)
	for _, path := range corpusLogs(t) {
		logText := readText(t, path)
		for _, opp := range []struct{ name, list string }{{"no-opp", ""}, {"opp", assumedOppDeck}} {
			t.Run(filepath.Base(path)+"/"+opp.name, func(t *testing.T) {
				res := importCorpus(t, logText, deckText, opp.list)
				g := res.Game
				me, oppName := g.State().Sides[state.P1].Name, g.State().Sides[state.P2].Name
				if me == "" || oppName == "" || me == oppName {
					t.Fatalf("names %q and %q", me, oppName)
				}
				like, _ := practise(t, g)

				sg, _, got := saveAndOpen(t, g, state.P1)
				if !ValidSavedID(sg.ID) || g.SavedID() != sg.ID || got.SavedID() != sg.ID {
					t.Errorf("saved id %q, game %q, opened %q", sg.ID, g.SavedID(), got.SavedID())
				}
				if sg.Version != SavedGameVersion || sg.Source != "import" || sg.Owner != state.P1 || sg.Mode != ModeReview {
					t.Errorf("saved game version %d source %q owner %q mode %q", sg.Version, sg.Source, sg.Owner, sg.Mode)
				}
				if sg.Findings != 2 {
					t.Errorf("findings %d, want 2", sg.Findings)
				}
				if !slices.Equal(sg.LikeMain, []string{like}) {
					t.Errorf("draws like main %v, want [%s]", sg.LikeMain, like)
				}
				if sg.Players[state.P1] != me || sg.Players[state.P2] != OpponentName {
					t.Errorf("players %v", sg.Players)
				}
				if !got.likeMain[like] {
					t.Errorf("opened game's %s does not repeat main's draws", like)
				}
				sameRestored(t, g, got, me, oppName)

				// A draw on the like line still repeats main's draw.
				for _, x := range []*Game{g, got} {
					if err := x.Checkout(like); err != nil {
						t.Fatal(err)
					}
					if _, err := x.Undo(1); err != nil {
						t.Fatal(err)
					}
				}
				wd, err := g.Draw(state.P1, state.ActorHuman, 1)
				if err != nil {
					t.Fatal(err)
				}
				gd, err := got.Draw(state.P1, state.ActorHuman, 1)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(normState(g.State(), oppName), got.State()) || !slices.Equal(wd.Events, gd.Events) {
					t.Error("a draw on the line repeating main's draws differs after opening")
				}

				// Saving the opened game again keeps its id and changes
				// nothing but the time it was saved.
				again, err := got.Saved(state.P1, nil)
				if err != nil {
					t.Fatal(err)
				}
				if again.ID != sg.ID {
					t.Errorf("opened game saved as %q, want %q", again.ID, sg.ID)
				}
				if again2, _ := g.Saved(state.P1, nil); again2.ID != sg.ID {
					t.Errorf("original saved again as %q, want %q", again2.ID, sg.ID)
				}
			})
		}
	}
}

// TestSavedRoundTripNewGame: a game started on the playmat opens from its
// saved file to the same moves and boards on every line, with both names
// unchanged, in play mode, with its owner kept.
func TestSavedRoundTripNewGame(t *testing.T) {
	m := NewManager(t.TempDir(), cardstest.New())
	seed := uint64(1)
	m.Rand = func() *rand.Rand { seed++; return rand.New(rand.NewPCG(seed, 99)) }
	g, _, err := m.New(context.Background(), NewGameRequest{ID: "t1", DeckP1: testDeck, DeckP2: testDeck, Names: map[state.Seat]string{state.P1: "Nic", state.P2: "Bob"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := g.SetMode(ModeReview); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Draw(state.P1, state.ActorHuman, 1); err != nil {
		t.Fatal(err)
	}
	fork := g.Head()
	if _, err := g.Draw(state.P2, state.ActorClaude, 2); err != nil {
		t.Fatal(err)
	}
	if err := g.Annotate(g.Head(), "claude", "Bob drew two", nil); err != nil {
		t.Fatal(err)
	}
	if err := g.Annotate(fork, "claude", "Drew first", validFinding()); err != nil {
		t.Fatal(err)
	}
	if _, err := g.JumpTo(fork, "try"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Shuffle(state.P1, state.ActorHuman, state.P1); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Draw(state.P1, state.ActorHuman, 3); err != nil {
		t.Fatal(err)
	}
	if err := g.SetDrawsLikeMain(true); err != nil {
		t.Fatal(err)
	}
	if err := g.Annotate(g.Head(), "Nic", "Bob would have been stuck", nil); err != nil {
		t.Fatal(err)
	}
	if err := g.SetMode(ModePlay); err != nil {
		t.Fatal(err)
	}

	sg, file, got := saveAndOpen(t, g, state.P2)
	if sg.Source != "play" || sg.Owner != state.P2 || sg.Mode != ModePlay || sg.Record != nil || sg.Findings != 1 {
		t.Errorf("saved game source %q owner %q mode %q record %v findings %d", sg.Source, sg.Owner, sg.Mode, sg.Record, sg.Findings)
	}
	if sg.Players[state.P1] != "Nic" || sg.Players[state.P2] != "Bob" {
		t.Errorf("players %v, want both names kept", sg.Players)
	}
	if !bytes.Contains(file, []byte(`"Bob drew two"`)) || !bytes.Contains(file, []byte(`"Bob would have been stuck"`)) {
		t.Error("a new game's notes lost a player's name")
	}
	if got.Mode() != ModePlay {
		t.Errorf("opened in %s mode, want play", got.Mode())
	}
	if got.ID != "t1" {
		t.Errorf("opened game id %q, want t1", got.ID)
	}
	if got.State().Sides[state.P2].Name != "Bob" {
		t.Errorf("p2 is %q after opening, want Bob", got.State().Sides[state.P2].Name)
	}
	sameRestored(t, g, got, "", "")
	if _, ok := got.Record(); ok {
		t.Error("opened new game has a record")
	}
	if again, err := got.Saved(state.P2, nil); err != nil || again.ID != sg.ID || again.Owner != state.P2 {
		t.Errorf("saved again as %q owner %q (%v), want %q owner p2", again.ID, again.Owner, err, sg.ID)
	}
}

// hiddenAndBasis lists p2's cards p1 cannot see on the board v (seat view),
// and the basis the reveal view r gives each.
func hiddenAndBasis(t *testing.T, v, r state.BoardView) map[state.IID]string {
	t.Helper()
	out := map[state.IID]string{}
	revealed := map[state.IID]state.CardView{}
	rs := r.Sides[state.P2]
	for _, c := range rs.Hand {
		revealed[c.IID] = c
	}
	for _, p := range rs.Prizes {
		if p.Card != nil {
			revealed[p.Card.IID] = *p.Card
		}
	}
	s := v.Sides[state.P2]
	check := func(c state.CardView) {
		if !c.Hidden {
			return
		}
		if c.Name != "" || c.Def != "" {
			t.Errorf("p1's view names p2's hidden card %s as %q", c.IID, c.Name)
		}
		rc, ok := revealed[c.IID]
		if !ok || rc.Name == "" || rc.Hidden {
			t.Errorf("the reveal view does not show p2's hidden card %s: %+v", c.IID, rc)
		}
		out[c.IID] = rc.Basis
	}
	for _, c := range s.Hand {
		check(c)
	}
	for _, p := range s.Prizes {
		if p.Card != nil {
			check(*p.Card)
		}
	}
	if len(s.Deck) != 0 {
		t.Errorf("p1's view lists p2's deck")
	}
	return out
}

// TestSavedKeepsHiddenCards: after opening, the player's view still hides
// the opponent's unrevealed cards exactly as before, and the full view
// still marks them as assumed with the same basis, on the real game and on
// a line with sampled cards.
func TestSavedKeepsHiddenCards(t *testing.T) {
	deckText := corpusDeck(t)
	res := importCorpus(t, readText(t, donkLogPath), deckText, assumedOppDeck)
	g := res.Game
	opp := g.State().Sides[state.P2].Name
	list, _, err := NewManager(t.TempDir(), nil).ParseDeck(context.Background(), assumedOppDeck, "opponent deck")
	if err != nil {
		t.Fatal(err)
	}
	path, err := g.log.PathTo(g.Head())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.JumpTo(path[len(path)/2].ID, "sampled"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.SampleHidden(state.P2, state.ActorClaude, list, 7); err != nil {
		t.Fatal(err)
	}
	_, _, got := saveAndOpen(t, g, state.P1)

	for _, branch := range []string{store.MainBranch, "sampled"} {
		for _, x := range []*Game{g, got} {
			if err := x.Checkout(branch); err != nil {
				t.Fatal(err)
			}
		}
		wv, err := g.View(state.P1, "test", "test")
		if err != nil {
			t.Fatal(err)
		}
		gv, err := got.View(state.P1, "test", "test")
		if err != nil {
			t.Fatal(err)
		}
		wr, err := g.View("", "test", "test")
		if err != nil {
			t.Fatal(err)
		}
		gr, err := got.View("", "test", "test")
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range []*state.BoardView{&wv, &wr} {
			s := v.Sides[state.P2]
			if s.Name != opp {
				t.Fatalf("original p2 name %q, want %q", s.Name, opp)
			}
			s.Name = OpponentName
			v.Sides[state.P2] = s
		}
		if !reflect.DeepEqual(wv, gv) {
			t.Errorf("%s: p1's view differs after opening", branch)
		}
		if !reflect.DeepEqual(wr, gr) {
			t.Errorf("%s: the reveal view differs after opening", branch)
		}
		want := hiddenAndBasis(t, wv, wr)
		hidden := hiddenAndBasis(t, gv, gr)
		if len(hidden) == 0 {
			t.Fatalf("%s: p1's view hides none of p2's cards after opening", branch)
		}
		if !reflect.DeepEqual(want, hidden) {
			t.Errorf("%s: hidden cards and bases %v, restored %v", branch, want, hidden)
		}
		sampled := 0
		for iid, basis := range hidden {
			switch basis {
			case "reference", "observed":
			case "sampled":
				sampled++
			default:
				t.Errorf("%s: hidden card %s has basis %q, not an assumed one", branch, iid, basis)
			}
		}
		if branch == "sampled" && sampled == 0 {
			t.Errorf("sampled line: no hidden card marked sampled after opening (%v)", hidden)
		}
	}
}

// donkSaved imports the donk game with an assumed list and returns it,
// its owner's and opponent's names.
func donkGame(t *testing.T) (*Game, string, string) {
	t.Helper()
	res := importCorpus(t, readText(t, donkLogPath), corpusDeck(t), assumedOppDeck)
	g := res.Game
	return g, g.State().Sides[state.P1].Name, g.State().Sides[state.P2].Name
}

// decodeSetup returns a saved game's setup payload.
func decodeSetup(t *testing.T, sg SavedGame) state.SetupPayload {
	t.Helper()
	for _, e := range sg.Log.Events {
		if e.Type == state.EvSetup {
			var p state.SetupPayload
			if err := json.Unmarshal(e.Payload, &p); err != nil {
				t.Fatal(err)
			}
			return p
		}
	}
	t.Fatal("no setup event")
	return state.SetupPayload{}
}

func profileOpponent(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	var p struct {
		Opponent string `json:"opponent"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatal(err)
	}
	return p.Opponent
}

// TestSavedRemovesOpponentName checks each field that can hold the
// opponent's name holds OpponentName instead in a saved imported game,
// while the owner's name stays, and the game still opens.
func TestSavedRemovesOpponentName(t *testing.T) {
	g, me, opp := donkGame(t)
	if me != "NicJackson" || opp != "LeDjo23" {
		t.Fatalf("names %q, %q", me, opp)
	}
	ctx := context.Background()
	list, _, err := NewManager(t.TempDir(), nil).ParseDeck(ctx, assumedOppDeck, "opponent deck")
	if err != nil {
		t.Fatal(err)
	}
	path, err := g.log.PathTo(g.Head())
	if err != nil {
		t.Fatal(err)
	}
	mid := path[len(path)/2].ID
	if err := g.Annotate(mid, "claude", "LeDjo23 got the donk; NicJackson's Solrock had no backup", nil); err != nil {
		t.Fatal(err)
	}
	f := validFinding()
	f.Better = "bench a second Pokémon before LeDjo23's turn"
	f.Principle = "Against LeDjo23's Alakazam, never leave the Bench empty"
	if err := g.Annotate(path[3].ID, "claude", "Left LeDjo23 a donk", f); err != nil {
		t.Fatal(err)
	}
	branch, err := g.JumpTo(mid, "vs-LeDjo23")
	if err != nil {
		t.Fatal(err)
	}
	if err := g.SetDrawsLikeMain(true); err != nil {
		t.Fatal(err)
	}
	if _, err := g.SampleHidden(state.P2, state.ActorClaude, list, 3); err != nil {
		t.Fatal(err)
	}
	if _, err := g.AddEffect(state.P1, state.ActorHuman, "LeDjo23's Pokémon take 30 less damage", state.P2, "", 0, ""); err != nil {
		t.Fatal(err)
	}

	sg, err := g.Saved(state.P2, map[state.Seat]string{state.P2: "LeDjo23's Alakazam"})
	if err != nil {
		t.Fatal(err)
	}
	if sg.Owner != state.P1 {
		t.Errorf("owner %q, want p1 for an imported game", sg.Owner)
	}

	t.Run("players", func(t *testing.T) {
		if sg.Players[state.P1] != me || sg.Players[state.P2] != OpponentName {
			t.Errorf("players %v", sg.Players)
		}
	})
	t.Run("setup names", func(t *testing.T) {
		p := decodeSetup(t, sg)
		if p.Names[state.P1] != me || p.Names[state.P2] != OpponentName {
			t.Errorf("setup names %v", p.Names)
		}
	})
	t.Run("setup profile", func(t *testing.T) {
		orig := g.log.Event(1)
		var op state.SetupPayload
		if err := json.Unmarshal(orig.Payload, &op); err != nil {
			t.Fatal(err)
		}
		if profileOpponent(t, op.Profile) != opp {
			t.Fatalf("original setup profile names %q, want %q", profileOpponent(t, op.Profile), opp)
		}
		p := decodeSetup(t, sg)
		if got := profileOpponent(t, p.Profile); got != OpponentName {
			t.Errorf("setup profile opponent %q", got)
		}
		// Everything else in the profile is kept.
		if !reflect.DeepEqual(normProfile(t, op.Profile, opp), normProfile(t, p.Profile, opp)) {
			t.Error("setup profile changed beyond the name")
		}
	})
	t.Run("assume profile", func(t *testing.T) {
		n := 0
		for i, e := range sg.Log.Events {
			if e.Type != state.EvAssume {
				continue
			}
			var p, op state.AssumePayload
			if err := json.Unmarshal(e.Payload, &p); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(g.log.Event(i+1).Payload, &op); err != nil {
				t.Fatal(err)
			}
			if len(op.Profile) == 0 {
				continue
			}
			n++
			if profileOpponent(t, op.Profile) != opp {
				t.Fatalf("original assume profile names %q", profileOpponent(t, op.Profile))
			}
			if got := profileOpponent(t, p.Profile); got != OpponentName {
				t.Errorf("assume event %d profile opponent %q", e.ID, got)
			}
			if !reflect.DeepEqual(op.Cards, p.Cards) {
				t.Errorf("assume event %d cards changed", e.ID)
			}
		}
		if n == 0 {
			t.Fatal("no assume event with a profile")
		}
	})
	t.Run("action labels", func(t *testing.T) {
		labels := map[string]bool{}
		for _, a := range sg.Log.Actions {
			labels[a.Label] = true
			if names.Contains(a.Label, opp) {
				t.Errorf("label %q names the opponent", a.Label)
			}
		}
		for _, want := range []string{
			"Opponent's Turn",
			"NicJackson's Turn",
			"Opponent drew 7 cards for the opening hand.",
			"Opponent's Budew used Itchy Pollen on NicJackson's Solrock for 20 damage. NicJackson's Solrock took 10 more damage because of Grass Weakness.",
			"Effect: Opponent's Pokémon take 30 less damage",
		} {
			if !labels[want] {
				t.Errorf("no action labelled %q", want)
			}
		}
	})
	t.Run("game id", func(t *testing.T) {
		if !strings.HasSuffix(g.log.Header.Game, "-ledjo23") {
			t.Fatalf("original game id %q", g.log.Header.Game)
		}
		want := strings.TrimSuffix(g.log.Header.Game, "-ledjo23") + "-opponent"
		if sg.Log.Header.Game != want {
			t.Errorf("game id %q, want %q", sg.Log.Header.Game, want)
		}
	})
	t.Run("notes and findings", func(t *testing.T) {
		var texts []string
		var finding *store.Finding
		for _, a := range sg.Log.Annotations {
			texts = append(texts, a.Text)
			if a.Finding != nil {
				finding = a.Finding
			}
		}
		if !slices.Contains(texts, "Opponent got the donk; NicJackson's Solrock had no backup") {
			t.Errorf("notes %q", texts)
		}
		if finding == nil {
			t.Fatal("no finding")
		}
		if finding.What != "Left Opponent a donk" ||
			finding.Better != "bench a second Pokémon before Opponent's turn" ||
			finding.Principle != "Against Opponent's Alakazam, never leave the Bench empty" {
			t.Errorf("finding %+v", *finding)
		}
		for _, s := range texts {
			if strings.Contains(s, opp) {
				t.Errorf("note %q names the opponent", s)
			}
		}
	})
	t.Run("effect text", func(t *testing.T) {
		n := 0
		for _, e := range sg.Log.Events {
			if e.Type != state.EvEffect {
				continue
			}
			var p state.EffectPayload
			if err := json.Unmarshal(e.Payload, &p); err != nil {
				t.Fatal(err)
			}
			if p.Op == "add" {
				n++
				if p.Effect.Text != "Opponent's Pokémon take 30 less damage" {
					t.Errorf("effect text %q", p.Effect.Text)
				}
			}
		}
		if n != 1 {
			t.Fatalf("%d effects added, want 1", n)
		}
	})
	t.Run("branch name", func(t *testing.T) {
		if branch != "vs-LeDjo23" {
			t.Fatalf("branch %q", branch)
		}
		if _, ok := sg.Log.Branches["vs-Opponent"]; !ok {
			t.Errorf("branches %v, want vs-Opponent", sg.Log.Branches)
		}
		if _, ok := sg.Log.Branches[branch]; ok {
			t.Errorf("branch %q kept its name", branch)
		}
		if sg.Log.Branches["vs-Opponent"] != g.log.Branches()[branch] {
			t.Error("renamed branch's head moved")
		}
		if sg.Log.Current != "vs-Opponent" || !slices.Equal(sg.LikeMain, []string{"vs-Opponent"}) {
			t.Errorf("current %q, draws like main %v", sg.Log.Current, sg.LikeMain)
		}
	})
	t.Run("record", func(t *testing.T) {
		r := sg.Record
		if r == nil {
			t.Fatal("no record")
		}
		if strings.Contains(r.Log, opp) || !strings.Contains(r.Log, "Opponent's Turn") || !strings.Contains(r.Log, me) {
			t.Error("record log still names the opponent, or lost the owner")
		}
		if r.Me != me {
			t.Errorf("record me %q", r.Me)
		}
		if r.Check != r.sum() {
			t.Error("record not sealed again")
		}
		if parsed, ok, err := ParseRecord(r.JSON()); err != nil || !ok || parsed != *r {
			t.Errorf("record does not verify: ok %v, %v", ok, err)
		}
	})
	t.Run("deck labels", func(t *testing.T) {
		if sg.Labels[state.P2] != "Opponent's Alakazam" {
			t.Errorf("labels %v", sg.Labels)
		}
	})
	t.Run("whole file", func(t *testing.T) {
		file, err := sg.JSON()
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(file, []byte(opp)) || bytes.Contains(bytes.ToLower(file), []byte(strings.ToLower(opp))) {
			t.Error("file names the opponent")
		}
		if !bytes.Contains(file, []byte(me)) {
			t.Error("file lost the owner's name")
		}
		parsed, err := ParseSaved(file)
		if err != nil {
			t.Fatal(err)
		}
		got, err := NewManager(t.TempDir(), nil).Open(parsed)
		if err != nil {
			t.Fatal(err)
		}
		if err := got.Checkout("vs-Opponent"); err != nil {
			t.Fatal(err)
		}
		if err := g.Checkout(branch); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(normState(g.State(), opp), got.State()) {
			t.Error("the renamed branch's board differs after opening")
		}
		if !got.likeMain["vs-Opponent"] {
			t.Error("the renamed branch no longer repeats main's draws")
		}
	})
}

// TestSavedCorpusNamesOpponentNowhere: no corpus game's saved file holds
// its opponent's name, in any case, while the owner's name and the name of
// every card in the game are intact.
func TestSavedCorpusNamesOpponentNowhere(t *testing.T) {
	deckText := corpusDeck(t)
	for _, path := range corpusLogs(t) {
		logText := readText(t, path)
		for _, opp := range []struct{ name, list string }{{"no-opp", ""}, {"opp", assumedOppDeck}} {
			t.Run(filepath.Base(path)+"/"+opp.name, func(t *testing.T) {
				g := importCorpus(t, logText, deckText, opp.list).Game
				st := g.State()
				me, oppName := st.Sides[state.P1].Name, st.Sides[state.P2].Name
				practise(t, g)
				if err := g.Annotate(1, "claude", oppName+" opened strong", nil); err != nil {
					t.Fatal(err)
				}
				sg, file, _ := saveAndOpen(t, g, state.P1)
				if bytes.Contains(file, []byte(oppName)) {
					t.Errorf("saved file names the opponent %q", oppName)
				}
				if !bytes.Contains(file, []byte(me)) {
					t.Errorf("saved file lost the owner's name %q", me)
				}
				for iid, c := range st.Cards {
					if c.Name != "" && !bytes.Contains(file, []byte(c.Name)) {
						t.Errorf("saved file lost card %s's name %q", iid, c.Name)
					}
				}
				if sg.Record == nil || !strings.Contains(sg.Record.Log, me) {
					t.Error("record log lost the owner's name")
				}
			})
		}
	}
}

// TestSavedGameIDLowercase: the game id holds the opponent's name
// lowercased; a saved game's id holds the placeholder lowercased in its
// place, whatever case the opponent's name was in.
func TestSavedGameIDLowercase(t *testing.T) {
	deckText := corpusDeck(t)
	for _, path := range corpusLogs(t) {
		t.Run(filepath.Base(path), func(t *testing.T) {
			g := importCorpus(t, readText(t, path), deckText, "").Game
			opp := g.State().Sides[state.P2].Name
			id := g.log.Header.Game
			suffix := "-" + strings.ToLower(nonID.ReplaceAllString(opp, ""))
			if !strings.HasSuffix(id, suffix) {
				t.Fatalf("game id %q does not end in %q", id, suffix)
			}
			sg, err := g.Saved(state.P1, nil)
			if err != nil {
				t.Fatal(err)
			}
			if want := strings.TrimSuffix(id, suffix) + "-opponent"; sg.Log.Header.Game != want {
				t.Errorf("saved game id %q, want %q", sg.Log.Header.Game, want)
			}
		})
	}
}

// TestSavedOpponentNamedLikeCard: an opponent whose name is a card's name
// still saves and opens to the same game, and the cards keep their names.
func TestSavedOpponentNamedLikeCard(t *testing.T) {
	deckText := corpusDeck(t)
	orig := readText(t, donkLogPath)
	for _, card := range []string{"Iono", "Budew"} {
		t.Run(card, func(t *testing.T) {
			logText := names.Replace(orig, []names.Replacement{{Name: "LeDjo23", With: card}})
			if strings.Contains(logText, "LeDjo23") {
				t.Fatal("name not replaced in the log")
			}
			g := importCorpus(t, logText, deckText, assumedOppDeck).Game
			st := g.State()
			if st.Sides[state.P2].Name != card {
				t.Fatalf("opponent %q, want %q", st.Sides[state.P2].Name, card)
			}
			practise(t, g)
			_, _, got := saveAndOpen(t, g, state.P1)
			if got.State().Sides[state.P2].Name != OpponentName {
				t.Errorf("opened opponent %q", got.State().Sides[state.P2].Name)
			}
			// The boards (and so every card's name) match on every line,
			// the opponent's side name aside.
			cur := g.log.Current()
			for name := range g.log.Branches() {
				for _, x := range []*Game{g, got} {
					if err := x.Checkout(name); err != nil {
						t.Fatal(err)
					}
				}
				if !reflect.DeepEqual(normState(g.State(), card), got.State()) {
					t.Errorf("branch %s: board differs after opening", name)
				}
				wp, _ := g.log.PathTo(g.log.Head())
				gp, _ := got.log.PathTo(got.log.Head())
				if len(wp) != len(gp) {
					t.Fatalf("branch %s: %d events, restored %d", name, len(wp), len(gp))
				}
			}
			if err := got.Checkout(cur); err != nil {
				t.Fatal(err)
			}
			for iid, c := range st.Cards {
				if got.State().Cards[iid] == nil || got.State().Cards[iid].Name != c.Name {
					t.Errorf("card %s is %q after opening, want %q", iid, got.State().Cards[iid].Name, c.Name)
				}
			}
		})
	}
}

// TestSavedBranchNamesDoNotCollide: two branches whose names differ only by
// the opponent's name both survive saving, under different names neither
// of which names the opponent.
func TestSavedBranchNamesDoNotCollide(t *testing.T) {
	g, _, opp := donkGame(t)
	path, err := g.log.PathTo(g.Head())
	if err != nil {
		t.Fatal(err)
	}
	a, b := path[len(path)/2].ID, path[len(path)/3].ID
	if _, err := g.JumpTo(a, "line-"+opp); err != nil {
		t.Fatal(err)
	}
	if err := g.SetDrawsLikeMain(true); err != nil {
		t.Fatal(err)
	}
	if _, err := g.JumpTo(b, "line-Opponent"); err != nil {
		t.Fatal(err)
	}
	sg, err := g.Saved(state.P1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(sg.Log.Branches) != 3 {
		t.Fatalf("branches %v, want 3", sg.Log.Branches)
	}
	heads := map[int]bool{}
	for name, head := range sg.Log.Branches {
		heads[head] = true
		if strings.Contains(name, opp) || strings.Contains(strings.ToLower(name), strings.ToLower(opp)) {
			t.Errorf("saved branch %q names the opponent", name)
		}
	}
	if !heads[a] || !heads[b] {
		t.Errorf("branch heads %v, want %d and %d", sg.Log.Branches, a, b)
	}
	if sg.Log.Branches[sg.Log.Current] != b {
		t.Errorf("current branch %q is not the one at %d", sg.Log.Current, b)
	}
	if len(sg.LikeMain) != 1 || sg.Log.Branches[sg.LikeMain[0]] != a {
		t.Errorf("draws like main %v, want the branch at %d", sg.LikeMain, a)
	}
	file, err := sg.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(file, []byte(opp)) {
		t.Error("saved file names the opponent")
	}
	if _, got := writeAndOpen(t, sg); len(got.Branches()) != 3 {
		t.Errorf("opened game has branches %v", got.Branches())
	}
}

// TestSavedOpensWithoutImporter: a saved game opens to the same events
// even when the importer would now build its log differently (a different
// card catalogue, or a record whose battle log no longer matches), because
// opening never runs the importer.
func TestSavedOpensWithoutImporter(t *testing.T) {
	deckText := corpusDeck(t)
	logText := readText(t, donkLogPath)
	ctx := context.Background()

	// At import, the catalogue knows the opponent's Budew, a card the log
	// names without a code.
	db := cardstest.New()
	db["tst-99"] = &cards.Card{ID: "tst-99", Name: "Budew", Category: "Pokemon", Stage: "Basic", HP: 30, Types: []string{"Grass"}}
	res, err := NewManager(t.TempDir(), db).Import(ctx, ImportRequest{Log: logText, Deck: deckText, Seed: 5})
	if err != nil {
		t.Fatal(err)
	}
	g := res.Game
	solrock := 0
	for _, c := range g.State().Cards {
		if c.Name == "Budew" && c.Def == "tst-99" {
			solrock++
		}
	}
	if solrock == 0 {
		t.Fatal("no Budew resolved at import")
	}
	sg, err := g.Saved(state.P1, nil)
	if err != nil {
		t.Fatal(err)
	}

	// The importer now (no catalogue) builds the same log differently.
	now, err := NewManager(t.TempDir(), nil).Import(ctx, ImportRequest{Log: logText, Deck: deckText, Seed: 5})
	if err != nil {
		t.Fatal(err)
	}
	if reflect.DeepEqual(now.Game.log.Snapshot().Events, g.log.Snapshot().Events) {
		t.Fatal("the importer builds the log the same way without the catalogue; the test proves nothing")
	}

	// Opened without the catalogue: the saved events, card for card.
	_, got := writeAndOpen(t, sg)
	if !reflect.DeepEqual(got.log.Snapshot().Events, sg.Log.Events) {
		t.Error("opened events differ from the saved events")
	}
	n := 0
	for _, c := range got.State().Cards {
		if c.Name == "Budew" && c.Def == "tst-99" {
			n++
		}
	}
	if n != solrock {
		t.Errorf("%d Budew with the import's print after opening, want %d", n, solrock)
	}
	sameRestored(t, g, got, g.State().Sides[state.P1].Name, g.State().Sides[state.P2].Name)

	// A record whose battle log and seed no longer build this game (sealed
	// again, so it verifies) still opens to the identical event tree.
	tampered := sg
	r := *sg.Record
	r.Log = "not a battle log at all"
	r.Seed = 999
	r = r.Seal()
	tampered.Record = &r
	_, got2 := writeAndOpen(t, tampered)
	if !reflect.DeepEqual(got2.log.Snapshot().Events, sg.Log.Events) || !reflect.DeepEqual(got2.log.Branches(), sg.Log.Branches) {
		t.Error("a record with another battle log changed the opened game")
	}
	if rec, ok := got2.Record(); !ok || rec != r {
		t.Error("opened game does not carry the saved record")
	}

	// And with no record at all.
	bare := sg
	bare.Record = nil
	_, got3 := writeAndOpen(t, bare)
	if !reflect.DeepEqual(got3.log.Snapshot().Events, sg.Log.Events) {
		t.Error("a saved game without a record opened differently")
	}
}

// TestSavedMetadata: the result, findings count and default deck labels
// come from the real game whichever line is current, and labels given
// are kept by later saves.
func TestSavedMetadata(t *testing.T) {
	g, _, _ := donkGame(t)
	if _, err := g.JumpTo(5, "early"); err != nil {
		t.Fatal(err)
	}
	sg, err := g.Saved(state.P1, nil)
	if err != nil {
		t.Fatal(err)
	}
	// LeDjo23 wins the donk; only Budew's attack line names damage.
	if sg.Result != state.P2 {
		t.Errorf("result %q, want p2", sg.Result)
	}
	if !reflect.DeepEqual(sg.Labels, map[state.Seat]string{state.P2: "Budew"}) {
		t.Errorf("labels %v, want p2 Budew", sg.Labels)
	}
	if sg.Findings != 0 {
		t.Errorf("findings %d", sg.Findings)
	}
	if _, err := g.Saved(state.P1, map[state.Seat]string{state.P1: "Mega Lucario"}); err != nil {
		t.Fatal(err)
	}
	sg, _ = g.Saved(state.P1, nil)
	if sg.Labels[state.P1] != "Mega Lucario" || sg.Labels[state.P2] != "Budew" {
		t.Errorf("labels %v after labelling p1", sg.Labels)
	}
	// An opened game keeps its labels for later saves.
	_, got := writeAndOpen(t, sg)
	again, _ := got.Saved(state.P1, nil)
	if !reflect.DeepEqual(again.Labels, sg.Labels) {
		t.Errorf("opened game saved with labels %v, want %v", again.Labels, sg.Labels)
	}
}

// TestSavedTooBig: a saved game over the size limit is refused.
func TestSavedTooBig(t *testing.T) {
	_, g := newTestGame(t)
	if err := g.Annotate(g.Head(), "claude", strings.Repeat("x", MaxSavedGame), nil); err != nil {
		t.Fatal(err)
	}
	sg, err := g.Saved(state.P1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sg.JSON(); err == nil || !strings.Contains(err.Error(), "too big") {
		t.Errorf("err %v, want one saying the game is too big", err)
	}
}

// TestParseSavedRefuses: a newer version, a file without the marker and
// garbage are refused.
func TestParseSavedRefuses(t *testing.T) {
	_, g := newTestGame(t)
	sg, err := g.Saved(state.P1, nil)
	if err != nil {
		t.Fatal(err)
	}
	file, err := sg.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(file, []byte(`{"tcgreplay_saved_game":1,`)) {
		t.Errorf("file starts %q, want the marker first", file[:min(40, len(file))])
	}
	newer := bytes.Replace(file, []byte(`"tcgreplay_saved_game":1`), []byte(`"tcgreplay_saved_game":2`), 1)
	if _, err := ParseSaved(newer); err == nil || !strings.Contains(err.Error(), "version 2") {
		t.Errorf("newer version: err %v", err)
	}
	for name, b := range map[string][]byte{
		"garbage":   []byte("not json at all"),
		"no marker": []byte(`{"id":"sg-20261128-0123abcd"}`),
		"zero":      bytes.Replace(file, []byte(`"tcgreplay_saved_game":1`), []byte(`"tcgreplay_saved_game":0`), 1),
		"truncated": file[:len(file)/2],
		"empty":     nil,
	} {
		if _, err := ParseSaved(b); !errors.Is(err, ErrSavedDamaged) {
			t.Errorf("%s: err %v, want ErrSavedDamaged", name, err)
		}
	}
	if back, err := ParseSaved(file); err != nil || back.ID != sg.ID {
		t.Errorf("own file: %v", err)
	}
}

// TestOpenRefuses: Open refuses a damaged snapshot, a bad id, an unknown
// mode, a branch repeating main's draws that does not exist and a record
// whose check does not match, and keeps the game open.
func TestOpenRefuses(t *testing.T) {
	g, _, _ := donkGame(t)
	if _, err := g.JumpTo(10, "try"); err != nil {
		t.Fatal(err)
	}
	if err := g.SetDrawsLikeMain(true); err != nil {
		t.Fatal(err)
	}
	if err := g.Annotate(10, "claude", "note", nil); err != nil {
		t.Fatal(err)
	}
	good, err := g.Saved(state.P1, nil)
	if err != nil {
		t.Fatal(err)
	}
	// clone deep-copies good through its file.
	clone := func() SavedGame {
		b, err := good.JSON()
		if err != nil {
			t.Fatal(err)
		}
		sg, err := ParseSaved(b)
		if err != nil {
			t.Fatal(err)
		}
		return sg
	}
	cases := map[string]func(*SavedGame){
		"bad id":          func(sg *SavedGame) { sg.ID = "../../etc/passwd" },
		"no id":           func(sg *SavedGame) { sg.ID = "" },
		"unknown mode":    func(sg *SavedGame) { sg.Mode = "spectate" },
		"missing like":    func(sg *SavedGame) { sg.LikeMain = append(sg.LikeMain, "nowhere") },
		"main like":       func(sg *SavedGame) { sg.LikeMain = []string{store.MainBranch} },
		"record check":    func(sg *SavedGame) { sg.Record.Seed++ },
		"event order":     func(sg *SavedGame) { sg.Log.Events[3].ID = 99 },
		"event parent":    func(sg *SavedGame) { sg.Log.Events[3].Parent = 50 },
		"branch head":     func(sg *SavedGame) { sg.Log.Branches["try"] = 1 << 20 },
		"no branches":     func(sg *SavedGame) { sg.Log.Branches = nil },
		"current missing": func(sg *SavedGame) { sg.Log.Current = "gone" },
		"note on nothing": func(sg *SavedGame) { sg.Log.Annotations[0].Event = 1 << 20 },
		"schema":          func(sg *SavedGame) { sg.Log.Header.Schema = 99 },
		"bad payload":     func(sg *SavedGame) { sg.Log.Events[0].Payload = json.RawMessage(`{"cards":"x"}`) },
	}
	for name, damage := range cases {
		t.Run(name, func(t *testing.T) {
			m := NewManager(t.TempDir(), nil)
			open, err := m.Open(clone())
			if err != nil {
				t.Fatalf("undamaged file: %v", err)
			}
			sg := clone()
			damage(&sg)
			if _, err := m.Open(sg); err == nil {
				t.Fatal("damaged saved game opened")
			}
			if cur, err := m.Current(); err != nil || cur != open {
				t.Errorf("refused open replaced the game open (%v)", err)
			}
		})
	}
	m := NewManager(t.TempDir(), nil)
	sg := clone()
	sg.ID = "nope"
	if _, err := m.Open(sg); !errors.Is(err, ErrSavedDamaged) {
		t.Errorf("bad id: err %v, want ErrSavedDamaged", err)
	}
	sg = clone()
	sg.Record.Log += " "
	if _, err := m.Open(sg); !errors.Is(err, ErrSavedDamaged) {
		t.Errorf("record check: err %v, want ErrSavedDamaged", err)
	}
}

// TestValidSavedID checks the saved-game id form.
func TestValidSavedID(t *testing.T) {
	for id, want := range map[string]bool{
		"sg-20261128-0123abcd":  true,
		"sg-20261128-0123ABCD":  false,
		"sg-2026112-0123abcd":   false,
		"sg-20261128-0123abc":   false,
		"sg-20261128-0123abcd/": false,
		"x-20261128-0123abcd":   false,
		"":                      false,
	} {
		if got := ValidSavedID(id); got != want {
			t.Errorf("ValidSavedID(%q) = %v, want %v", id, got, want)
		}
	}
	_, g := newTestGame(t)
	if g.SavedID() != "" {
		t.Errorf("unsaved game has id %q", g.SavedID())
	}
	sg, err := g.Saved(state.P1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !ValidSavedID(sg.ID) || g.SavedID() != sg.ID {
		t.Errorf("saved id %q, game %q", sg.ID, g.SavedID())
	}
}
