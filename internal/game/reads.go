package game

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/nicholasjackson/tcgreplay/internal/state"
	"github.com/nicholasjackson/tcgreplay/internal/store"
)

// cardLabel renders a card for logs, hiding it unless viewer may see it.
func cardLabel(st *state.State, iid state.IID, visible bool) string {
	if !visible {
		return string(iid) + " (hidden)"
	}
	return fmt.Sprintf("%s %s", iid, st.Name(iid))
}

func stackName(st *state.State, l state.Loc) string {
	s, err := st.Stack(l)
	if err != nil || s.Top() == "" {
		return l.String()
	}
	return fmt.Sprintf("%s (%s)", l, st.Name(s.Top()))
}

// describe renders one event as text. before and after are the states
// around it; viewer "" means no redaction.
func describe(e *state.Event, before, after *state.State, viewer state.Seat) string {
	p, err := e.Decode()
	if err != nil {
		return err.Error()
	}
	who := string(e.Seat)
	if who == "" {
		who = string(e.Actor)
	}
	switch p := p.(type) {
	case *state.SetupPayload:
		n := map[state.Seat]int{}
		for _, c := range p.Cards {
			n[c.Owner]++
		}
		return fmt.Sprintf("setup: p1 %d cards, p2 %d cards, bench %d, prizes %d", n[state.P1], n[state.P2], p.BenchSize, p.PrizeCount)
	case *state.MovePayload:
		from := "?"
		if p.From != nil {
			from = p.From.String()
		}
		owner := after.Cards[p.IID].Owner
		visible := viewer == "" ||
			(p.From != nil && p.From.Zone.IsPublic()) || p.To.Zone.IsPublic() ||
			after.KnownTo(p.IID, viewer) || before.KnownTo(p.IID, viewer)
		to := p.To
		if to.Seat == "" && to.Zone != state.Stadium {
			to.Seat = owner
		}
		if p.From != nil && p.From.Zone == state.Deck && p.From.Pos != nil && *p.From.Pos == state.Top && p.To.Zone == state.Hand {
			return fmt.Sprintf("%s drew %s", owner, cardLabel(after, p.IID, visible))
		}
		if p.From != nil && p.From.Zone == state.Prizes && p.To.Zone == state.Hand {
			return fmt.Sprintf("%s took prize %s", owner, cardLabel(after, p.IID, visible))
		}
		label := cardLabel(after, p.IID, visible)
		if p.Pair != "" {
			pairVisible := viewer == "" ||
				(p.From != nil && p.From.Zone.IsPublic()) || p.To.Zone.IsPublic() ||
				after.KnownTo(p.Pair, viewer) || before.KnownTo(p.Pair, viewer)
			label += " + " + cardLabel(after, p.Pair, pairVisible)
		}
		s := fmt.Sprintf("%s moved %s %s → %s", who, label, from, to)
		if p.As != "" && p.As != state.AsPokemon {
			s += " as " + p.As
		}
		if p.Face != "" {
			s += " face " + p.Face
		}
		return s
	case *state.SwapPayload:
		return fmt.Sprintf("%s swapped %s with %s", who, stackName(before, p.A), stackName(before, p.B))
	case *state.ShufflePayload:
		return fmt.Sprintf("%s shuffled %s's deck", who, p.Seat)
	case *state.DeclarePayload:
		return fmt.Sprintf("%s used %s %s from %s", who, p.Kind, p.Name, stackName(before, p.At))
	case *state.CoinPayload:
		return fmt.Sprintf("%s flipped: %s", who, strings.Join(p.Results, ", "))
	case *state.DamagePayload:
		old := 0
		if s, err := before.Stack(p.Target); err == nil && s != nil {
			old = s.Damage
		}
		return fmt.Sprintf("%s set damage on %s: %d → %d", who, stackName(before, p.Target), old, p.Value)
	case *state.ConditionPayload:
		if p.On {
			return fmt.Sprintf("%s made %s %s", who, stackName(before, p.Target), p.Condition)
		}
		return fmt.Sprintf("%s cleared %s on %s", who, p.Condition, stackName(before, p.Target))
	case *state.EffectPayload:
		if p.Op == "remove" {
			return fmt.Sprintf("%s removed effect %s", who, p.Effect.ID)
		}
		s := fmt.Sprintf("%s added effect %s on %s: %s", who, p.Effect.ID, p.Effect.Seat, p.Effect.Text)
		if p.Effect.UntilTurn > 0 {
			s += fmt.Sprintf(" (until end of turn %d (%s))", state.Round(p.Effect.UntilTurn), after.TurnSeat(p.Effect.UntilTurn))
		}
		return s
	case *state.RevealPayload:
		names := make([]string, len(p.IIDs))
		for i, iid := range p.IIDs {
			names[i] = cardLabel(after, iid, true)
		}
		return fmt.Sprintf("%s revealed %s", who, strings.Join(names, ", "))
	case *state.TurnPayload:
		return fmt.Sprintf("turn %d %s (%s)", state.Round(p.Number), p.Phase, e.Seat)
	case *state.AssumePayload:
		return fmt.Sprintf("assumed identities for %d hidden cards", len(p.Cards))
	}
	return string(e.Type)
}

// LogLine is one rendered event. Turn is the combined turn and TurnSeat
// the player whose half of it the event falls in ("" during setup).
type LogLine struct {
	ID          int      `json:"id"`
	Turn        int      `json:"turn"`
	TurnSeat    string   `json:"turn_seat,omitempty"`
	Seat        string   `json:"seat,omitempty"`
	Action      string   `json:"action,omitempty"`
	Label       string   `json:"label,omitempty"`
	Text        string   `json:"text"`
	Annotations []string `json:"annotations,omitempty"`
}

// newLogLine renders e, with st the state just after it.
func (g *Game) newLogLine(e *state.Event, st *state.State, text string) LogLine {
	line := LogLine{
		ID: e.ID, Turn: state.Round(e.Turn), TurnSeat: string(st.TurnSeat(e.Turn)),
		Seat: string(e.Seat), Action: e.Action, Text: text,
	}
	if a := g.log.Action(e.Action); a != nil {
		line.Label = a.Label
	}
	return line
}

func (l LogLine) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "#%d T%d", l.ID, l.Turn)
	if l.TurnSeat != "" {
		b.WriteString(" " + l.TurnSeat)
	}
	if l.Action != "" {
		fmt.Fprintf(&b, " [%s %s]", l.Action, l.Label)
	}
	b.WriteString(" " + l.Text)
	for _, a := range l.Annotations {
		b.WriteString("\n    ✎ " + a)
	}
	return b.String()
}

// Log renders events on the current branch after event since, redacted for
// viewer ("" for none).
// DeltaFor renders a write's events as viewer may see them, hiding cards
// that seat cannot see, the way the log does. viewer "" hides nothing.
// Events no longer on the current branch are skipped.
func (g *Game) DeltaFor(res *Result, viewer state.Seat) ([]string, error) {
	if res == nil || len(res.Events) == 0 {
		return []string{}, nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	want := map[int]bool{}
	for _, id := range res.Events {
		want[id] = true
	}
	path, err := g.log.PathTo(g.log.Head())
	if err != nil {
		return nil, err
	}
	st := state.New()
	out := []string{}
	for i := range path {
		e := &path[i]
		before := st
		if want[e.ID] {
			before = st.Clone()
		}
		if err := st.Apply(e); err != nil {
			return nil, err
		}
		if want[e.ID] {
			out = append(out, describe(e, before, st, viewer))
		}
	}
	return out, nil
}

func (g *Game) Log(since int, viewer state.Seat, tool string, actor string) ([]LogLine, error) {
	return g.BranchLog("", since, viewer, tool, actor)
}

// BranchLog is Log for the named branch, or the current one when branch
// is "". Reading another branch leaves the board where it is, so the
// assistant can read the real game while the player is on a practice
// branch.
func (g *Game) BranchLog(branch string, since int, viewer state.Seat, tool string, actor string) ([]LogLine, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.audit(tool, viewer, actor)
	head := g.log.Head()
	if branch != "" {
		h, ok := g.log.Branches()[branch]
		if !ok {
			return nil, fmt.Errorf("no branch %q: list_branches lists them", branch)
		}
		head = h
	}
	path, err := g.log.PathTo(head)
	if err != nil {
		return nil, err
	}
	st := state.New()
	var out []LogLine
	ids := map[int]bool{}
	for i := range path {
		e := &path[i]
		before := st.Clone()
		if err := st.Apply(e); err != nil {
			return nil, err
		}
		if e.ID <= since {
			continue
		}
		ids[e.ID] = true
		out = append(out, g.newLogLine(e, st, describe(e, before, st, viewer)))
	}
	notes := map[int][]string{}
	for _, a := range g.log.Annotations(ids) {
		notes[a.Event] = append(notes[a.Event], a.Author+": "+a.Text)
	}
	for i := range out {
		out[i].Annotations = notes[out[i].ID]
	}
	return out, nil
}

// eventsSince returns the events on the current branch after event since,
// oldest first, and false when since is not on the current branch. Call
// with g.mu held.
func (g *Game) eventsSince(since int) ([]state.Event, bool) {
	var out []state.Event
	for id := g.log.Head(); id != since; {
		if id == 0 {
			return nil, false
		}
		e := g.log.Event(id)
		if e == nil {
			return nil, false
		}
		out = append(out, *e)
		id = e.Parent
	}
	slices.Reverse(out)
	return out, true
}

// OnCurrentBranch reports whether event id (0 for the start of the game)
// is on the current branch, so a log since it reads that line's moves.
func (g *Game) OnCurrentBranch(id int) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return id == 0 || g.log.OnPath(id, g.log.Head())
}

// actionOf returns the action an event belongs to, or nil. Call with g.mu
// held.
func (g *Game) actionOf(id string) *store.Action {
	if id == "" {
		return nil
	}
	return g.log.Action(id)
}

func (g *Game) audit(tool string, viewer state.Seat, actor string) {
	view := "seat"
	if viewer == "" {
		view = "reveal"
	}
	g.log.LogRead(store.Read{Tool: tool, View: view, Viewer: viewer, Actor: actor, Head: g.log.Head(), Time: time.Now().UTC()})
}

// View projects the current state. viewer "" is the reveal view, which is
// only available in review mode.
func (g *Game) View(viewer state.Seat, tool, actor string) (state.BoardView, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if viewer == "" && g.mode != ModeReview {
		return state.BoardView{}, fmt.Errorf("the reveal view is only available in review mode")
	}
	g.audit(tool, viewer, actor)
	v := state.ViewSeat
	if viewer == "" {
		v = state.ViewReveal
	}
	return g.st.Project(v, viewer, g.hp), nil
}

// DeckCard is a card found by searching or looking at a deck.
type DeckCard struct {
	IID      state.IID `json:"iid"`
	Name     string    `json:"name"`
	Def      string    `json:"def,omitempty"`
	Category string    `json:"category,omitempty"`
	Kind     string    `json:"kind,omitempty"` // stage, trainer type or energy type
}

func (g *Game) deckCard(iid state.IID) DeckCard {
	c := g.st.Cards[iid]
	dc := DeckCard{IID: iid, Name: c.Name, Def: c.Def}
	if cc := g.card(g.st, iid); cc != nil {
		dc.Category = cc.Category
		dc.Kind = cmp.Or(cc.Stage, cc.TrainerType, cc.EnergyType)
		if cc.Category == "Pokemon" {
			dc.Kind += " " + strings.Join(cc.Types, "/")
		}
	}
	return dc
}

// SearchDeck lists whose deck sorted by category and name, never in true
// order. filter matches name, category, stage, trainer type, energy type or
// Pokémon type, case-insensitively; several words must all match.
func (g *Game) SearchDeck(whose state.Seat, filter, tool, actor string) ([]DeckCard, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	side, ok := g.st.Sides[whose]
	if !ok {
		return nil, fmt.Errorf("unknown seat %q", whose)
	}
	g.audit(tool, whose, actor)
	words := strings.Fields(strings.ToLower(filter))
	var out []DeckCard
	for _, iid := range side.Deck {
		dc := g.deckCard(iid)
		hay := strings.ToLower(strings.Join([]string{dc.Name, dc.Category, dc.Kind}, " "))
		match := true
		for _, w := range words {
			if !strings.Contains(hay, w) {
				match = false
				break
			}
		}
		if match {
			out = append(out, dc)
		}
	}
	order := map[string]int{"Pokemon": 0, "Trainer": 1, "Energy": 2}
	slices.SortFunc(out, func(a, b DeckCard) int {
		return cmp.Or(cmp.Compare(order[a.Category], order[b.Category]), cmp.Compare(a.Name, b.Name), cmp.Compare(a.IID, b.IID))
	})
	return out, nil
}

// DeckListRow is one card of a deck list with where its copies are.
type DeckListRow struct {
	DeckCard
	Count int `json:"count"`
	// Where counts copies by place: deck, prizes, hand, active, bench,
	// discard, lost, stadium, or hidden when the viewer cannot tell which
	// hidden place (deck or prizes; for an opponent, also hand).
	Where map[string]int `json:"where"`
}

// DeckList lists all of owner's cards by name, sorted like a decklist,
// with where each copy is as far as viewer can tell. viewer "" is the
// reveal view (review mode only), which places every copy exactly.
func (g *Game) DeckList(owner, viewer state.Seat, tool, actor string) ([]DeckListRow, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if _, ok := g.st.Sides[owner]; !ok {
		return nil, fmt.Errorf("unknown seat %q", owner)
	}
	if viewer == "" && g.mode != ModeReview {
		return nil, fmt.Errorf("the reveal view is only available in review mode")
	}
	g.audit(tool, viewer, actor)
	rows := map[string]*DeckListRow{}
	for _, cl := range g.st.Locations() {
		c := g.st.Cards[cl.IID]
		if c.Owner != owner {
			continue
		}
		where := string(cl.Loc.Zone)
		known := viewer == "" || cl.Loc.Zone.IsPublic() || g.st.KnownBy(cl.IID, viewer) || (cl.Loc.Zone == state.Hand && owner == viewer)
		if !known {
			where = "hidden"
		}
		r := rows[c.Name]
		if r == nil {
			r = &DeckListRow{DeckCard: g.deckCard(cl.IID), Where: map[string]int{}}
			rows[c.Name] = r
		}
		r.Count++
		r.Where[where]++
	}
	out := make([]DeckListRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, *r)
	}
	order := map[string]int{"Pokemon": 0, "Trainer": 1, "Energy": 2}
	slices.SortFunc(out, func(a, b DeckListRow) int {
		// Unknown cards (never named, no list assumed) go last.
		unknown := func(r DeckListRow) int {
			if r.Name == "" {
				return 1
			}
			return 0
		}
		return cmp.Or(cmp.Compare(unknown(a), unknown(b)), cmp.Compare(order[a.Category], order[b.Category]), cmp.Compare(a.Name, b.Name))
	})
	return out, nil
}

// LookTop returns the top n cards of whose deck, top first.
func (g *Game) LookTop(whose state.Seat, n int, tool, actor string) ([]DeckCard, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	side, ok := g.st.Sides[whose]
	if !ok {
		return nil, fmt.Errorf("unknown seat %q", whose)
	}
	g.audit(tool, whose, actor)
	n = min(n, len(side.Deck))
	out := make([]DeckCard, 0, n)
	for _, iid := range side.Deck[:n] {
		out = append(out, g.deckCard(iid))
	}
	return out, nil
}

// Warnings returns invariant violations and soft rule warnings for the
// current turn.
func (g *Game) Warnings() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append(g.st.Check(), g.turnWarnings()...)
}

// turnWarnings scans the current turn for soft rule breaches, after the
// standing warnings about the Stadium in play.
func (g *Game) turnWarnings() []string {
	w := g.stadiumWarnings()
	if g.st.Phase == state.PhaseSetup {
		return append(w, g.setupWarnings()...)
	}
	if g.st.Phase != state.PhasePlaying {
		return w
	}
	seat := g.st.Current
	var energy, retreats int
	supporters, stadiums := map[string]bool{}, map[string]bool{}
	for id := g.log.Head(); id != 0; {
		e := g.log.Event(id)
		if e == nil {
			break
		}
		id = e.Parent
		if e.Type == state.EvTurn {
			break
		}
		a := g.log.Action(e.Action)
		if a == nil || a.Seat != seat {
			continue
		}
		switch a.Kind {
		case "attach":
			if e.Type == state.EvMove && strings.Contains(string(e.Payload), `"as":"energy"`) {
				energy++
			}
		case "retreat":
			if e.Type == state.EvSwap {
				retreats++
			}
		case "trainer":
			if c := g.card(g.st, a.Source); c != nil {
				switch c.TrainerType {
				case "Supporter":
					supporters[a.ID] = true
				case "Stadium":
					// Completing a pair (a half joining as pair) is not
					// another Stadium played.
					if playsStadium(e) {
						stadiums[a.ID] = true
					}
				}
			}
		}
	}
	if energy > 1 {
		w = append(w, fmt.Sprintf("%s attached %d Energy from hand this turn", seat, energy))
	}
	if len(supporters) > 1 {
		w = append(w, fmt.Sprintf("%s played %d Supporters this turn", seat, len(supporters)))
	}
	if len(supporters) > 0 && g.st.Turn == 1 {
		w = append(w, "the player going first cannot play a Supporter on their first turn")
	}
	if len(stadiums) > 1 {
		w = append(w, fmt.Sprintf("%s played %d Stadiums this turn", seat, len(stadiums)))
	}
	if retreats > 1 {
		w = append(w, fmt.Sprintf("%s retreated %d times this turn", seat, retreats))
	}
	return append(w, g.benchWarnings()...)
}

// setupPlays names, in the order they are warned about, the kinds of action
// that wait for the game to start: during setup a player only places Basic
// Pokémon (and mulligans).
var setupPlays = []struct{ kind, what string }{
	{"trainer", "played a Trainer"},
	{"attach", "attached a card"},
	{"evolve", "evolved a Pokémon"},
	{"ability", "used an Ability"},
	{"retreat", "retreated"},
	{"attack", "attacked"},
}

// setupWarnings flags, while the game is still in setup, each kind of
// action a seat took that only belongs to a turn: playing a Trainer,
// attaching, evolving, an Ability, a retreat or an attack.
func (g *Game) setupWarnings() []string {
	done := map[state.Seat]map[string]bool{}
	for id := g.log.Head(); id != 0; {
		e := g.log.Event(id)
		if e == nil {
			break
		}
		id = e.Parent
		a := g.log.Action(e.Action)
		if a == nil || !a.Seat.Valid() {
			continue
		}
		if done[a.Seat] == nil {
			done[a.Seat] = map[string]bool{}
		}
		done[a.Seat][a.Kind] = true
	}
	var w []string
	for _, seat := range state.Seats {
		for _, p := range setupPlays {
			if done[seat][p.kind] {
				w = append(w, fmt.Sprintf("%s %s during setup: that waits until the game starts (start_game)", seat, p.what))
			}
		}
	}
	return w
}

// playsStadium reports whether e puts a Stadium into the spot other than as
// the second half joining a lone first half.
func playsStadium(e *state.Event) bool {
	if e.Type != state.EvMove {
		return false
	}
	p, err := e.Decode()
	if err != nil {
		return false
	}
	mv := p.(*state.MovePayload)
	return mv.To.Zone == state.Stadium && mv.As != state.AsPair
}

// stadiumWarnings are the standing warnings about the Stadium spot, shown
// for as long as it holds them: a lone half of a pair-played Stadium, and
// a pair made of two copies of one print.
func (g *Game) stadiumWarnings() []string {
	switch st := g.st.Stadium; len(st) {
	case 1:
		if c := g.card(g.st, st[0]); c != nil && c.PlayedAsPair {
			return []string{fmt.Sprintf("%s (%s) is played as a pair: play a second, different %s with it", c.Name, st[0], c.Name)}
		}
	case 2:
		if def := g.st.Cards[st[0]].Def; def != "" && def == g.st.Cards[st[1]].Def {
			return []string{fmt.Sprintf("the Stadium pair %s is two copies of the same print (%s): a pair needs two different prints", g.st.Name(st[0]), def)}
		}
	}
	return nil
}

// expandsBench matches the text of a Stadium that lets a bench hold 8
// (Area Zero Underdepths, Sky Field).
var expandsBench = regexp.MustCompile(`\b8 Pokémon on (?:their|his or her) Bench`)

// benchWarnings flags a bench holding more than BenchSize Pokémon without
// a Stadium in play that allows it, such as after the Stadium leaves.
func (g *Game) benchWarnings() []string {
	limit := g.st.BenchSize
	// Both halves of a pair share a name and text, so the first speaks for both.
	if len(g.st.Stadium) > 0 {
		if c := g.card(g.st, g.st.Stadium[0]); c != nil && expandsBench.MatchString(c.Effect) {
			limit = state.MaxBench
		}
	}
	var w []string
	for _, seat := range state.Seats {
		n := 0
		for _, b := range g.st.Sides[seat].Bench {
			if !b.Empty() {
				n++
			}
		}
		if n > limit {
			w = append(w, fmt.Sprintf("%s has %d Pokémon on the Bench, more than %d: discard down to %d unless a Stadium allows more", seat, n, limit, limit))
		}
	}
	return w
}

// BranchInfo describes a branch.
type BranchInfo struct {
	Name    string `json:"name"`
	Head    int    `json:"head"`
	Current bool   `json:"current"`
	Turn    int    `json:"turn"`
	// TurnSeat is the player whose half of Turn the head falls in.
	TurnSeat string `json:"turn_seat,omitempty"`
	Last     string `json:"last,omitempty"`
	// DrawsLikeMain is set on a branch whose draws repeat main's.
	DrawsLikeMain bool `json:"draws_like_main,omitempty"`
}

// Branches lists branches.
func (g *Game) Branches() []BranchInfo {
	g.mu.Lock()
	defer g.mu.Unlock()
	var out []BranchInfo
	for name, head := range g.log.Branches() {
		bi := BranchInfo{Name: name, Head: head, Current: name == g.log.Current(), DrawsLikeMain: g.likeMain[name]}
		if e := g.log.Event(head); e != nil {
			bi.Turn, bi.TurnSeat = state.Round(e.Turn), string(g.st.TurnSeat(e.Turn))
			if a := g.log.Action(e.Action); a != nil {
				bi.Last = a.Label
			}
		}
		out = append(out, bi)
	}
	slices.SortFunc(out, func(a, b BranchInfo) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

// Rewind creates branch name at eventID and checks it out. Nothing is
// deleted: the previous branch keeps its head.
func (g *Game) Rewind(eventID int, name string) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.log.Event(eventID) == nil {
		return "", fmt.Errorf("no event %d", eventID)
	}
	if name == "" {
		for i := 1; ; i++ {
			name = fmt.Sprintf("b-%d", i)
			if _, taken := g.log.Branches()[name]; !taken {
				break
			}
		}
	} else if _, taken := g.log.Branches()[name]; taken {
		return "", fmt.Errorf("branch %q already exists", name)
	}
	if err := g.log.Branch(name, eventID); err != nil {
		return "", err
	}
	if err := g.checkoutLocked(name, ChangeRewind); err != nil {
		return "", err
	}
	return name, nil
}

// JumpTo shows the position right after eventID, for jumping around the
// timeline. A branch named base (or base-2, base-3, ...) already at that
// event is reused; otherwise the first free name of those is created. The
// branch left behind keeps its head.
func (g *Game) JumpTo(eventID int, base string) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.log.Event(eventID) == nil {
		return "", fmt.Errorf("no event %d", eventID)
	}
	branches := g.log.Branches()
	for i := 1; ; i++ {
		name := base
		if i > 1 {
			name = fmt.Sprintf("%s-%d", base, i)
		}
		head, taken := branches[name]
		if taken && head != eventID {
			continue
		}
		if !taken {
			if err := g.log.Branch(name, eventID); err != nil {
				return "", err
			}
		}
		return name, g.checkoutLocked(name, ChangeRewind)
	}
}

// Undo steps the current branch back over its last n actions: its head
// moves to just before them. Nothing is deleted (the events stay in the
// log), but only moves made on the playmat can be undone, never an
// imported game's own history or the setup.
func (g *Game) Undo(n int) (int, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if n < 1 {
		n = 1
	}
	path, err := g.log.PathTo(g.log.Head())
	if err != nil {
		return 0, err
	}
	i := len(path)
	for k := 0; k < n && i > 0; k++ {
		i--
		for a := path[i].Action; a != "" && i > 0 && path[i-1].Action == a; {
			i--
		}
	}
	for _, e := range path[i:] {
		if e.Actor == state.ActorImport || e.Type == state.EvSetup {
			return 0, fmt.Errorf("can only undo moves made on the playmat; event %d is part of the game itself", e.ID)
		}
	}
	if i == len(path) {
		return 0, errors.New("nothing to undo")
	}
	head := path[i-1].ID
	branch := g.log.Current()
	if err := g.log.Branch(branch, head); err != nil {
		return 0, err
	}
	if err := g.checkoutLocked(branch, ChangeUndo); err != nil {
		return 0, err
	}
	return head, nil
}

// StepBackTo moves the current branch's head back to just after eventID,
// an earlier event on it: undo to a point, with no new branch. The events
// after it stay in the log. It refuses an event off the current line, the
// head itself, or one before the game was set up.
func (g *Game) StepBackTo(eventID int) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	path, err := g.log.PathTo(g.log.Head())
	if err != nil {
		return err
	}
	i := slices.IndexFunc(path, func(e state.Event) bool { return e.ID == eventID })
	switch {
	case i < 0:
		return fmt.Errorf("event %d is not on the current branch", eventID)
	case i == len(path)-1:
		return errors.New("that is already the latest event")
	}
	for _, e := range path[i+1:] {
		if e.Actor == state.ActorImport || e.Type == state.EvSetup {
			return fmt.Errorf("can only step back over moves made on the playmat; event %d is part of the game itself", e.ID)
		}
	}
	branch := g.log.Current()
	if err := g.log.Branch(branch, eventID); err != nil {
		return err
	}
	return g.checkoutLocked(branch, ChangeUndo)
}

// SetDrawsLikeMain makes the current branch's draws repeat main's, or
// draw from the top again. Each draw then takes the card main drew at the
// same point, matched by game turn and order within the turn, while that
// card is in the deck, so a what-if line keeps the real game's draws
// across shuffles.
func (g *Game) SetDrawsLikeMain(on bool) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	branch := g.log.Current()
	if branch == store.MainBranch {
		if on {
			return errors.New("main is the real game; make a branch with rewind to repeat its draws")
		}
		return nil
	}
	if g.likeMain == nil {
		g.likeMain = map[string]bool{}
	}
	g.likeMain[branch] = on
	return nil
}

// Checkout switches to an existing branch.
func (g *Game) Checkout(name string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.checkoutLocked(name, ChangeCheckout)
}

// checkoutLocked switches to branch name and tells listeners, with change
// saying why the board moved.
func (g *Game) checkoutLocked(name, change string) error {
	prev := g.log.Current()
	if err := g.log.Checkout(name); err != nil {
		return err
	}
	if err := g.refold(); err != nil {
		g.log.Checkout(prev)
		g.refold()
		return err
	}
	g.open = nil
	g.responder = ""
	g.handed = ""
	u := Update{Head: g.log.Head(), Branch: name, Change: change}
	for _, f := range g.listeners {
		f(u)
	}
	return nil
}

// Annotate attaches a comment to an event. With a finding, text is what
// happened: the finding is validated (see CheckFinding) and the note's text
// is derived from it with FormatFinding. Open boards refresh straight away.
func (g *Game) Annotate(eventID int, author, text string, f *store.Finding) error {
	a := store.Annotation{Event: eventID, Author: author, Text: text, Time: time.Now().UTC()}
	if f != nil {
		in := *f
		in.What = text
		checked, err := CheckFinding(in)
		if err != nil {
			return err
		}
		a.Finding = &checked
		a.Text = FormatFinding(checked)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if err := g.log.Annotate(a); err != nil {
		return err
	}
	u := Update{Head: g.log.Head(), Branch: g.log.Current(), Change: ChangeNote}
	for _, fn := range g.listeners {
		fn(u)
	}
	return nil
}

// Head returns the current head event id.
func (g *Game) Head() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.log.Head()
}
