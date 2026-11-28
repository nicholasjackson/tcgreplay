package store

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/nicholasjackson/tcgreplay/internal/state"
)

// sampleLog builds a log with two branches, actions, notes (one with a
// finding) and a read, on branch "try".
func sampleLog(t *testing.T) *Log {
	t.Helper()
	at := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	l := NewMemory(Header{Game: "g-1", Created: at, Source: "import"})
	ev := func(action string, typ state.EventType) state.Event {
		return state.Event{Action: action, Turn: 1, Actor: state.ActorHuman, Seat: state.P1, Type: typ, Payload: json.RawMessage(`{"n":1}`)}
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(l.PutAction(Action{ID: "a-1", Label: "draw", Seat: state.P1, Actor: state.ActorHuman}))
	must(l.Append([]state.Event{ev("a-1", "draw"), ev("a-1", "draw"), ev("", "draw")}))
	must(l.Branch("try", 2))
	must(l.Checkout("try"))
	must(l.PutAction(Action{ID: "a-2", Label: "attack", Kind: "attack", Seat: state.P1, Actor: state.ActorClaude}))
	must(l.Append([]state.Event{ev("a-2", "attack")}))
	must(l.Annotate(Annotation{Event: 2, Author: "claude", Text: "plain", Time: at}))
	must(l.Annotate(Annotation{Event: 4, Author: "claude", Text: "Finding (...)", Time: at, Finding: &Finding{Category: "sequencing", Verdict: "Mistake", Decision: "poor", Outcome: "bad", What: "w", Principle: "p"}}))
	must(l.LogRead(Read{Tool: "get_log", View: "reveal", Actor: "claude", Head: 4, Time: at}))
	return l
}

func TestSnapshotRoundTrip(t *testing.T) {
	l := sampleLog(t)
	b, err := json.Marshal(l.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	var s Snapshot
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	got, err := FromSnapshot(s)
	if err != nil {
		t.Fatal(err)
	}
	if got.Current() != "try" || got.Head() != 4 {
		t.Errorf("current %q head %d, want try 4", got.Current(), got.Head())
	}
	if !reflect.DeepEqual(got.Branches(), map[string]int{"main": 3, "try": 4}) {
		t.Errorf("branches = %v", got.Branches())
	}
	for id := 1; id <= 4; id++ {
		w, g := l.Event(id), got.Event(id)
		if g == nil || !reflect.DeepEqual(*w, *g) {
			t.Errorf("event %d = %+v, want %+v", id, g, w)
		}
	}
	if got.NextID() != 5 || got.NextActionID() != "a-3" {
		t.Errorf("next ids %d %q, want 5 a-3", got.NextID(), got.NextActionID())
	}
	if a := got.Action("a-2"); a == nil || a.Label != "attack" || a.Actor != state.ActorClaude {
		t.Errorf("action a-2 = %+v", a)
	}
	if !reflect.DeepEqual(got.Annotations(nil), l.Annotations(nil)) {
		t.Errorf("notes = %+v, want %+v", got.Annotations(nil), l.Annotations(nil))
	}
	if f := got.Annotations(nil)[1].Finding; f == nil || f.Category != "sequencing" {
		t.Errorf("finding lost: %+v", f)
	}
	if !reflect.DeepEqual(got.Reads(), l.Reads()) {
		t.Errorf("reads = %+v", got.Reads())
	}
	// The rebuilt log is independent of the original.
	got.Event(1).Payload[1] = 'X'
	if string(l.Event(1).Payload) != `{"n":1}` {
		t.Error("rebuilt log shares payload bytes with the original")
	}
}

func TestFromSnapshotRefusesDamage(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		edit       func(*Snapshot)
	}{
		{"schema", "schema 9", func(s *Snapshot) { s.Header.Schema = 9 }},
		{"ids out of order", "numbered", func(s *Snapshot) { s.Events[1].ID, s.Events[2].ID = 3, 2 }},
		{"missing parent", "parent 7", func(s *Snapshot) { s.Events[2].Parent = 7 }},
		{"self parent", "parent 2", func(s *Snapshot) { s.Events[1].Parent = 2 }},
		{"branch head", `branch "try" points at event 40`, func(s *Snapshot) { s.Branches["try"] = 40 }},
		{"current", `current branch "gone"`, func(s *Snapshot) { s.Current = "gone" }},
		{"no branches", "no branches", func(s *Snapshot) { s.Branches = nil }},
		{"note", "note on event 12", func(s *Snapshot) { s.Annotations[0].Event = 12 }},
		{"duplicate action", `action "a-1" twice`, func(s *Snapshot) { s.Actions[1].ID = "a-1" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := sampleLog(t).Snapshot()
			tc.edit(&s)
			l, err := FromSnapshot(s)
			if err == nil || l != nil {
				t.Fatalf("damaged snapshot loaded: %v", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not say %q", err, tc.want)
			}
		})
	}
}
