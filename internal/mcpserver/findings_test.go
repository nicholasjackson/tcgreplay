package mcpserver

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nicholasjackson/tcgreplay/internal/game"
)

func TestAnnotateFinding(t *testing.T) { forEachTransport(t, testAnnotateFinding) }

func testAnnotateFinding(t *testing.T, cs *mcp.ClientSession, m *game.Manager) {
	deck, err := os.ReadFile("../../testdata/decks/mega-lucario-ex-v12.txt")
	if err != nil {
		t.Fatal(err)
	}
	if out, isErr := call(t, cs, "new_game", map[string]any{"deck_p1": string(deck), "deck_p2": string(deck), "id": "f-1"}); isErr {
		t.Fatal(out)
	}
	g, err := m.Current()
	if err != nil {
		t.Fatal(err)
	}
	ev := g.Head()

	// Each part of a finding is its own field; the playmat writes the note.
	out, isErr := call(t, cs, "annotate", map[string]any{
		"event_id": ev, "text": "Benched the Mega before it could attack",
		"category": "prize-trade", "verdict": "Mistake", "decision": "poor", "outcome": "bad",
		"better": "keep it in hand until it can attack", "principle": "Bench a Mega only when it attacks next turn",
	})
	if isErr || out != "noted" {
		t.Fatalf("annotate finding: error %v: %s", isErr, out)
	}
	want := "Finding (prize-trade, verdict: Mistake, decision: poor, outcome: bad): Benched the Mega before it could attack. Better: keep it in hand until it can attack. Principle: Bench a Mega only when it attacks next turn."
	if log, _ := call(t, cs, "get_log", nil); !strings.Contains(log, want) {
		t.Fatalf("get_log lacks the finding %q:\n%s", want, log)
	}

	// Values outside the guide's lists are refused, naming the allowed ones.
	out, isErr = call(t, cs, "annotate", map[string]any{
		"event_id": ev, "text": "x", "category": "prize-trade", "verdict": "Blunder",
		"decision": "poor", "outcome": "bad", "principle": "p",
	})
	if !isErr || !strings.Contains(out, "Worth examining") || !strings.Contains(out, "Strong play") {
		t.Fatalf("unknown verdict: error %v: %s", isErr, out)
	}
	// A finding field without a category is a finding missing its category,
	// not a plain note.
	out, isErr = call(t, cs, "annotate", map[string]any{"event_id": ev, "text": "x", "verdict": "Good"})
	if !isErr || !strings.Contains(out, "sequencing") {
		t.Fatalf("finding without category: error %v: %s", isErr, out)
	}
	// A plain note is unchanged.
	if out, isErr := call(t, cs, "annotate", map[string]any{"event_id": ev, "text": "just a note"}); isErr {
		t.Fatal(out)
	}
	if log, _ := call(t, cs, "get_log", nil); strings.Count(log, "Finding (") != 1 || !strings.Contains(log, "just a note") {
		t.Fatalf("get_log after refusals and a plain note:\n%s", log)
	}
}

// TestAnnotateDescriptionsNameAllowedValues keeps the annotate tool's
// field descriptions in step with the game's lists.
func TestAnnotateDescriptionsNameAllowedValues(t *testing.T) {
	cs, _ := connect(t, transports[0])
	res, err := cs.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range res.Tools {
		if tool.Name != "annotate" {
			continue
		}
		schema := toolSchemaText(t, tool)
		for _, list := range [][]string{game.FindingCategories, game.FindingVerdicts, game.FindingDecisions, game.FindingOutcomes} {
			for _, v := range list {
				if !strings.Contains(schema, v) {
					t.Errorf("annotate's input schema does not name %q", v)
				}
			}
		}
		return
	}
	t.Fatal("no annotate tool")
}

func toolSchemaText(t *testing.T, tool *mcp.Tool) string {
	t.Helper()
	b, err := json.Marshal(tool.InputSchema)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
