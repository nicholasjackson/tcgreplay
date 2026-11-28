package game

import (
	"strings"
	"testing"

	"github.com/nicholasjackson/tcgreplay/internal/state"
	"github.com/nicholasjackson/tcgreplay/internal/store"
)

func validFinding() *store.Finding {
	return &store.Finding{
		Category: "sequencing", Verdict: "mistake", Decision: "Poor", Outcome: "bad",
		Better:    "draw with the Ability before attaching",
		Principle: "Draw before you commit",
	}
}

const wantFindingText = "Finding (sequencing, verdict: Mistake, decision: poor, outcome: bad): Attached before drawing. Better: draw with the Ability before attaching. Principle: Draw before you commit."

// notesOn returns the note lines every view shows for event id: the log,
// the board snapshot and playback.
func notesOn(t *testing.T, g *Game, id int) (log, board, playback []string) {
	t.Helper()
	lines, err := g.Log(0, state.P1, "test", "test")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range lines {
		if l.ID == id {
			log = l.Annotations
		}
	}
	snap, err := g.UISnapshot(state.P1, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range snap.Log {
		if l.ID == id {
			board = l.Annotations
		}
	}
	rep, err := g.Replay(state.P1, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range rep.Steps {
		playback = append(playback, s.Notes...)
	}
	return log, board, playback
}

func TestAnnotateFindingDerivesText(t *testing.T) {
	_, g := newTestGame(t)
	id := g.Head()
	if err := g.Annotate(id, "claude", "Attached before drawing", validFinding()); err != nil {
		t.Fatal(err)
	}
	want := "claude: " + wantFindingText
	log, board, playback := notesOn(t, g, id)
	// Playback captions show the text without its author.
	for name, got := range map[string][]string{"log": log, "board": board, "playback": {"claude: " + strings.Join(playback, "")}} {
		if len(got) != 1 || got[0] != want {
			t.Errorf("%s notes = %q, want [%q]", name, got, want)
		}
	}
	a := g.log.Annotations(nil)
	if len(a) != 1 || a[0].Finding == nil {
		t.Fatalf("annotations = %+v, want one with a finding", a)
	}
	f := *a[0].Finding
	if f.Verdict != "Mistake" || f.Decision != "poor" || f.What != "Attached before drawing" {
		t.Errorf("finding not canonical: %+v", f)
	}
}

func TestAnnotateFindingWithoutBetterLine(t *testing.T) {
	_, g := newTestGame(t)
	f := &store.Finding{Category: "none", Verdict: "Strong play", Decision: "good", Outcome: "good", Principle: "Gust the damaged Pokémon."}
	if err := g.Annotate(g.Head(), "claude", "Boss on the damaged ex.", f); err != nil {
		t.Fatal(err)
	}
	got := g.log.Annotations(nil)[0].Text
	want := "Finding (none, verdict: Strong play, decision: good, outcome: good): Boss on the damaged ex. Principle: Gust the damaged Pokémon."
	if got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
}

func TestAnnotateFindingRefusesUnknownValues(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*store.Finding)
		want []string
	}{
		{"category", func(f *store.Finding) { f.Category = "tempo" }, FindingCategories},
		{"verdict", func(f *store.Finding) { f.Verdict = "Blunder" }, FindingVerdicts},
		{"decision", func(f *store.Finding) { f.Decision = "ok" }, FindingDecisions},
		{"outcome", func(f *store.Finding) { f.Outcome = "" }, FindingOutcomes},
		{"principle", func(f *store.Finding) { f.Principle = " " }, []string{"principle"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, g := newTestGame(t)
			f := validFinding()
			tc.edit(f)
			err := g.Annotate(g.Head(), "claude", "Attached before drawing", f)
			if err == nil {
				t.Fatal("want a refusal")
			}
			for _, v := range tc.want {
				if !strings.Contains(err.Error(), v) {
					t.Errorf("error %q does not name %q", err, v)
				}
			}
			if n := len(g.log.Annotations(nil)); n != 0 {
				t.Errorf("%d notes added by a refused finding", n)
			}
		})
	}
	_, g := newTestGame(t)
	if err := g.Annotate(g.Head(), "claude", "  ", validFinding()); err == nil {
		t.Error("a finding without what happened was accepted")
	}
}

func TestAnnotatePlainNoteUnchanged(t *testing.T) {
	_, g := newTestGame(t)
	id := g.Head()
	if err := g.Annotate(id, "claude", "Finding (free text, as older assistants wrote it)", nil); err != nil {
		t.Fatal(err)
	}
	a := g.log.Annotations(nil)
	if len(a) != 1 || a[0].Finding != nil || a[0].Text != "Finding (free text, as older assistants wrote it)" {
		t.Errorf("plain note changed: %+v", a)
	}
	if err := g.Annotate(9999, "claude", "x", nil); err == nil {
		t.Error("a note on a missing event was accepted")
	}
}

func TestAnnotateRefreshesBoard(t *testing.T) {
	_, g := newTestGame(t)
	var got []Update
	g.Subscribe(func(u Update) { got = append(got, u) })
	if err := g.Annotate(g.Head(), "claude", "a note", nil); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Change != ChangeNote || got[0].Head != g.Head() {
		t.Fatalf("updates = %+v, want one note change at the head", got)
	}
	if err := g.Annotate(g.Head(), "claude", "x", &store.Finding{Category: "bad"}); err == nil || len(got) != 1 {
		t.Errorf("a refused finding notified listeners: %+v", got)
	}
}
