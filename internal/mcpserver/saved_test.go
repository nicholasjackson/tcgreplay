package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nicholasjackson/tcgreplay/internal/game"
	"github.com/nicholasjackson/tcgreplay/internal/savedgames"
	"github.com/nicholasjackson/tcgreplay/internal/state"
)

// fakePlayer keeps saved games in memory.
type fakePlayer struct {
	mu    sync.Mutex
	games map[string]game.SavedGame
	fail  error
	// refs and summary are what History and Summary answer; filters and
	// summaries record the calls.
	refs       []savedgames.FindingRef
	summary    string
	summaryErr error
	filters    []savedgames.Filter
	summaries  int
}

func newFakePlayer() *fakePlayer { return &fakePlayer{games: map[string]game.SavedGame{}} }

func entry(sg game.SavedGame) savedgames.Entry {
	return savedgames.Entry{ID: sg.ID, Saved: sg.Saved, Source: sg.Source, Owner: sg.Owner, Labels: sg.Labels, Result: sg.Result, Findings: sg.Findings}
}

func (f *fakePlayer) Save(_ context.Context, sg game.SavedGame) (savedgames.Entry, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return savedgames.Entry{}, f.fail
	}
	// Round-trip through the file form, as a real store does.
	b, err := sg.JSON()
	if err != nil {
		return savedgames.Entry{}, err
	}
	if sg, err = game.ParseSaved(b); err != nil {
		return savedgames.Entry{}, err
	}
	f.games[sg.ID] = sg
	return entry(sg), nil
}

func (f *fakePlayer) List(context.Context) ([]savedgames.Entry, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []savedgames.Entry
	for _, sg := range f.games {
		out = append(out, entry(sg))
	}
	slices.SortFunc(out, func(a, b savedgames.Entry) int { return b.Saved.Compare(a.Saved) })
	return out, nil
}

func (f *fakePlayer) Get(_ context.Context, id string) (game.SavedGame, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	sg, ok := f.games[id]
	if !ok {
		return game.SavedGame{}, savedgames.ErrNotFound
	}
	return sg, nil
}

func (f *fakePlayer) Delete(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.games[id]; !ok {
		return savedgames.ErrNotFound
	}
	delete(f.games, id)
	return nil
}

func (f *fakePlayer) DeleteAll(context.Context) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := len(f.games)
	f.games = map[string]game.SavedGame{}
	return n, nil
}

func (f *fakePlayer) History(_ context.Context, flt savedgames.Filter) ([]savedgames.FindingRef, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.filters = append(f.filters, flt)
	return f.refs, nil
}

func (f *fakePlayer) Summary(context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.summaries++
	return f.summary, f.summaryErr
}

func (f *fakePlayer) only(t *testing.T) game.SavedGame {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.games) != 1 {
		t.Fatalf("%d saved games, want 1", len(f.games))
	}
	for _, sg := range f.games {
		return sg
	}
	panic("unreachable")
}

// savedHook is a SavedGames hook answering p for every request.
func savedHook(p savedgames.Player) func(context.Context, *mcp.RequestExtra) (savedgames.Player, error) {
	return func(context.Context, *mcp.RequestExtra) (savedgames.Player, error) { return p, nil }
}

// connectSaved connects to a server with saved games kept in p.
func connectSaved(t *testing.T, tr transport, p savedgames.Player) (*mcp.ClientSession, *game.Manager) {
	t.Helper()
	return connectServer(t, tr, &Server{Version: "test", SavedGames: savedHook(p)})
}

func finding(ev int) map[string]any {
	return map[string]any{"event_id": ev, "text": "Benched the Mega early", "category": "prize-trade", "verdict": "Mistake", "decision": "poor", "outcome": "bad", "principle": "Bench a Mega only when it attacks next turn"}
}

func importDonk(t *testing.T, cs *mcp.ClientSession) {
	t.Helper()
	deck, err := os.ReadFile("../../testdata/decks/mega-lucario-ex-v12.txt")
	if err != nil {
		t.Skip("corpus deck missing")
	}
	log, err := os.ReadFile("../../testdata/logs/2026-10-11_ledjo23_alakazam-donk.txt")
	if err != nil {
		t.Skip("corpus log missing")
	}
	if out, isErr := call(t, cs, "import_log", map[string]any{"log": string(log), "deck": string(deck)}); isErr {
		t.Fatal(out)
	}
}

func TestFindingSavesTheGame(t *testing.T) {
	for _, tr := range transports {
		t.Run(tr.name, func(t *testing.T) {
			p := newFakePlayer()
			cs, m := connectSaved(t, tr, p)
			importDonk(t, cs)
			g, _ := m.Current()
			// A plain note saves nothing.
			if out, _ := call(t, cs, "annotate", map[string]any{"event_id": 3, "text": "a plain note"}); out != "noted" {
				t.Fatalf("plain note: %s", out)
			}
			if es, _ := p.List(context.Background()); len(es) != 0 {
				t.Fatalf("a plain note saved the game: %+v", es)
			}
			out, isErr := call(t, cs, "annotate", finding(3))
			if isErr || !strings.HasPrefix(out, "noted; game saved as sg-") {
				t.Fatalf("first finding: %v %s", isErr, out)
			}
			first := p.only(t)
			if first.Findings != 1 || first.ID != g.SavedID() {
				t.Errorf("saved %+v, want 1 finding under the game's id", first)
			}
			// A later finding updates the same saved game.
			if out, _ := call(t, cs, "annotate", finding(5)); !strings.Contains(out, first.ID) {
				t.Fatalf("second finding: %s", out)
			}
			if got := p.only(t); got.Findings != 2 {
				t.Errorf("after the second finding the saved copy has %d findings", got.Findings)
			}
			// A save that fails never fails the note.
			p.fail = errors.New("store down")
			if out, isErr := call(t, cs, "annotate", finding(6)); isErr || !strings.Contains(out, "could not be saved: store down") {
				t.Errorf("failed save: %v %s", isErr, out)
			}
		})
	}
}

func TestSaveGameOnRequest(t *testing.T) {
	for _, tr := range transports {
		t.Run(tr.name, func(t *testing.T) {
			p := newFakePlayer()
			cs, _ := connectSaved(t, tr, p)
			// An imported game without findings, with labels.
			importDonk(t, cs)
			out, isErr := call(t, cs, "save_game", map[string]any{"my_deck": "Mega Lucario ex", "opp_deck": "Alakazam"})
			if isErr {
				t.Fatal(out)
			}
			sg := p.only(t)
			if sg.Findings != 0 || sg.Labels[state.P1] != "Mega Lucario ex" || sg.Labels[state.P2] != "Alakazam" || sg.Owner != state.P1 {
				t.Errorf("saved import %+v", sg)
			}
			if !strings.Contains(out, sg.ID) || !strings.Contains(out, `"result": "lost"`) {
				t.Errorf("save_game result %s", out)
			}
			// A played game, saved as the player's seat (p1 by default).
			deck, _ := os.ReadFile("../../testdata/decks/mega-lucario-ex-v12.txt")
			if out, isErr := call(t, cs, "new_game", map[string]any{"deck_p1": string(deck), "deck_p2": string(deck)}); isErr {
				t.Fatal(out)
			}
			if out, isErr := call(t, cs, "save_game", map[string]any{"my_deck": "Lucario"}); isErr {
				t.Fatal(out)
			}
			es, _ := p.List(context.Background())
			if len(es) != 2 {
				t.Fatalf("list after two saves = %+v", es)
			}
			var played savedgames.Entry
			for _, e := range es {
				if e.Source == "play" {
					played = e
				}
			}
			if played.Owner != state.P1 || played.Labels[state.P1] != "Lucario" {
				t.Errorf("played game entry %+v", played)
			}
		})
	}
}

func TestSavedGamesListAndDelete(t *testing.T) {
	for _, tr := range transports {
		t.Run(tr.name, func(t *testing.T) {
			p := newFakePlayer()
			cs, _ := connectSaved(t, tr, p)
			out, _ := call(t, cs, "saved_games", nil)
			if !strings.Contains(out, "No saved games yet") {
				t.Errorf("empty list: %s", out)
			}
			importDonk(t, cs)
			call(t, cs, "annotate", finding(3))
			id := p.only(t).ID
			out, isErr := call(t, cs, "saved_games", nil)
			var list struct {
				Summary string `json:"summary"`
				Games   []struct {
					ID       string `json:"id"`
					Findings int    `json:"findings"`
					Result   string `json:"result"`
					OppDeck  string `json:"opp_deck"`
				} `json:"games"`
			}
			if isErr || json.Unmarshal([]byte(out), &list) != nil {
				t.Fatalf("saved_games: %v %s", isErr, out)
			}
			if !strings.HasPrefix(out, "{\n  \"summary\": \"1 saved game. To delete one, call delete_saved_game with its id; to delete them all, call it with all set to true") {
				t.Errorf("list does not open with the count and how to delete: %s", out)
			}
			if len(list.Games) != 1 || list.Games[0].ID != id || list.Games[0].Findings != 1 || list.Games[0].Result != "lost" || list.Games[0].OppDeck == "" {
				t.Errorf("list games = %+v", list.Games)
			}
			for _, args := range []map[string]any{{"id": "sg-20200101-00000000"}, {"id": "../x"}} {
				if out, isErr := call(t, cs, "delete_saved_game", args); !isErr || !strings.Contains(out, "no saved game has that id") {
					t.Errorf("delete %v: %v %s", args, isErr, out)
				}
			}
			if out, isErr := call(t, cs, "delete_saved_game", nil); !isErr {
				t.Errorf("delete with no id: %s", out)
			}
			if out, isErr := call(t, cs, "delete_saved_game", map[string]any{"id": id}); isErr || !strings.Contains(out, id) {
				t.Fatalf("delete: %v %s", isErr, out)
			}
			call(t, cs, "save_game", nil)
			if out, isErr := call(t, cs, "delete_saved_game", map[string]any{"all": true}); isErr || out != "Deleted 1 saved game." {
				t.Errorf("delete all: %v %s", isErr, out)
			}
		})
	}
}

func TestOpenSavedGame(t *testing.T) {
	for _, tr := range transports {
		t.Run(tr.name, func(t *testing.T) {
			p := newFakePlayer()
			cs, m := connectServer(t, tr, &Server{Version: "test", SavedGames: savedHook(p), BoardURL: "https://playmat.example/board"})
			importDonk(t, cs)
			if out, isErr := call(t, cs, "rewind", map[string]any{"event_id": 10, "name": "try"}); isErr {
				t.Fatal(out)
			}
			call(t, cs, "annotate", finding(3))
			saved, _ := m.Current()
			want := saved.Head()
			// Replace the game, then open the saved one.
			deck, _ := os.ReadFile("../../testdata/decks/mega-lucario-ex-v12.txt")
			call(t, cs, "new_game", map[string]any{"deck_p1": string(deck), "deck_p2": string(deck)})
			id := p.only(t).ID
			out, isErr := call(t, cs, "open_saved_game", map[string]any{"id": id})
			if isErr {
				t.Fatal(out)
			}
			g, _ := m.Current()
			if g == saved || g.SavedID() != id || g.Branch() != "try" || g.Head() != want || g.Mode() != game.ModeReview {
				t.Errorf("opened game: id %q branch %q head %d (want %d) mode %s", g.SavedID(), g.Branch(), g.Head(), want, g.Mode())
			}
			if !strings.Contains(out, `"board": "https://playmat.example/board"`) || !strings.Contains(out, `"try"`) {
				t.Errorf("open result: %s", out)
			}
			if out, isErr := call(t, cs, "open_saved_game", map[string]any{"id": "sg-20200101-00000000"}); !isErr || !strings.Contains(out, "no saved game has that id") {
				t.Errorf("open unknown: %v %s", isErr, out)
			}
		})
	}
}

func TestNoSavedToolsWithoutHook(t *testing.T) {
	cs, _ := connect(t, transports[0])
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range res.Tools {
		switch tool.Name {
		case "save_game", "saved_games", "open_saved_game", "delete_saved_game", "get_history":
			t.Errorf("%s offered without a saved-games hook", tool.Name)
		}
	}
	cs, _ = connectSaved(t, transports[0], newFakePlayer())
	res, _ = cs.ListTools(context.Background(), nil)
	n := 0
	for _, tool := range res.Tools {
		switch tool.Name {
		case "save_game", "saved_games", "open_saved_game", "delete_saved_game", "get_history":
			n++
		}
	}
	if n != 5 {
		t.Errorf("%d saved-game tools with the hook, want 5", n)
	}
}
