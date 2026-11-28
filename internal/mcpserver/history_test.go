package mcpserver

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nicholasjackson/tcgreplay/internal/guides"
	"github.com/nicholasjackson/tcgreplay/internal/savedgames"
	"github.com/nicholasjackson/tcgreplay/internal/state"
	"github.com/nicholasjackson/tcgreplay/internal/store"
)

const testSummary = "Findings recorded in 2 saved games: 3, of which 2 are things to work on.\nMost frequent mistake categories:\n- sequencing: 2 (Lucario vs Dragapult 2)"

// guideText calls the guide tool for name.
func guideText(t *testing.T, cs *mcp.ClientSession, name string) string {
	t.Helper()
	out, isErr := call(t, cs, "guide", map[string]any{"name": name})
	if isErr {
		t.Fatal(out)
	}
	return out
}

func TestGuideEndsWithPlayersHistory(t *testing.T) {
	for _, tr := range transports {
		t.Run(tr.name, func(t *testing.T) {
			p := newFakePlayer()
			p.summary = testSummary
			cs, _ := connectSaved(t, tr, p)
			for _, g := range guides.List() {
				got := guideText(t, cs, g.Name)
				if summaryGuides[g.Name] {
					if want := g.Text + "\n\n## This player's history\n\n" + testSummary; got != want {
						t.Errorf("%s: want the guide followed by the summary, got the last 300 bytes:\n%s", g.Name, got[max(0, len(got)-300):])
					}
				} else if got != g.Text {
					t.Errorf("%s: a guide that takes no summary changed", g.Name)
				}
			}
			for _, name := range []string{"review-game", "replay-drill", "before-you-move"} {
				if !summaryGuides[name] {
					t.Errorf("%s does not take the summary", name)
				}
			}
			// The static prompts never carry player data.
			for _, g := range guides.List() {
				res, err := cs.GetPrompt(context.Background(), &mcp.GetPromptParams{Name: g.Name})
				if err != nil {
					t.Fatal(err)
				}
				if text := res.Messages[0].Content.(*mcp.TextContent).Text; text != g.Text {
					t.Errorf("prompt %s carries more than the guide", g.Name)
				}
			}
		})
	}
}

func TestGuideUnchangedWithoutHistory(t *testing.T) {
	for name, s := range map[string]*Server{
		"no hook":     {Version: "test"},
		"no findings": {Version: "test", SavedGames: savedHook(newFakePlayer())},
		"summary fails": {Version: "test", SavedGames: savedHook(func() *fakePlayer {
			p := newFakePlayer()
			p.summary, p.summaryErr = testSummary, errors.New("store down")
			return p
		}())},
		"player refused": {Version: "test", SavedGames: func(context.Context, *mcp.RequestExtra) (savedgames.Player, error) {
			return nil, errors.New("sign in required")
		}},
	} {
		t.Run(name, func(t *testing.T) {
			cs, _ := connectServer(t, transports[0], s)
			for _, g := range guides.List() {
				if got := guideText(t, cs, g.Name); got != g.Text {
					t.Errorf("%s changed", g.Name)
				}
			}
		})
	}
}

func TestGetHistory(t *testing.T) {
	for _, tr := range transports {
		t.Run(tr.name, func(t *testing.T) {
			p := newFakePlayer()
			cs, _ := connectSaved(t, tr, p)
			if out, isErr := call(t, cs, "get_history", nil); isErr || !strings.HasPrefix(out, "No findings match") {
				t.Errorf("empty history: %v %s", isErr, out)
			}
			p.refs = []savedgames.FindingRef{{Game: "sg-20261101-0000000a", Event: 12, Turn: 4, Seat: state.P1, Matchup: "Lucario vs Dragapult",
				Finding: store.Finding{Category: "sequencing", Verdict: "Mistake", Decision: "poor", Outcome: "bad", What: "Attached before drawing", Principle: "Draw first"}}}
			out, isErr := call(t, cs, "get_history", map[string]any{"category": "sequencing", "verdict": "Mistake", "matchup": "Dragapult", "limit": 5})
			if isErr {
				t.Fatal(out)
			}
			for _, want := range []string{`"count": 1`, `"game": "sg-20261101-0000000a"`, `"event": 12`, `"turn": 4`, `"matchup": "Lucario vs Dragapult"`, `"principle": "Draw first"`} {
				if !strings.Contains(out, want) {
					t.Errorf("history lacks %s:\n%s", want, out)
				}
			}
			if got := p.filters[len(p.filters)-1]; !reflect.DeepEqual(got, savedgames.Filter{Category: "sequencing", Verdict: "Mistake", Matchup: "Dragapult", Limit: 5}) {
				t.Errorf("filter passed on = %+v", got)
			}
		})
	}
}
