package savedgames

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/nicholasjackson/tcgreplay/internal/game"
	"github.com/nicholasjackson/tcgreplay/internal/state"
	"github.com/nicholasjackson/tcgreplay/internal/store"
)

// withFindings is a saved game of opp's deck with one finding per entry,
// each on its own event (event i+1, turn i+1, p1's).
func withFindings(id string, at time.Time, opp string, fs ...store.Finding) game.SavedGame {
	sg := saved(id, at, len(fs), opp)
	for i, f := range fs {
		sg.Log.Events = append(sg.Log.Events, state.Event{ID: i + 1, Parent: i, Turn: i + 1, Seat: state.P1, Type: state.EvTurn, Payload: json.RawMessage(`{}`)})
		f := f
		sg.Log.Annotations = append(sg.Log.Annotations, store.Annotation{Event: i + 1, Author: "claude", Text: "Finding (...)", Finding: &f})
	}
	// A free-text note is not counted.
	if len(fs) > 0 {
		sg.Log.Annotations = append(sg.Log.Annotations, store.Annotation{Event: 1, Author: "claude", Text: "Finding (sequencing, decision: poor): written by hand"})
	}
	sg.Log.Branches = map[string]int{"main": len(fs)}
	return sg
}

func fnd(cat, verdict, decision, principle string) store.Finding {
	return store.Finding{Category: cat, Verdict: verdict, Decision: decision, Outcome: "bad", What: "w", Principle: principle}
}

func TestHistoryFilters(t *testing.T) {
	forEachBackend(t, func(t *testing.T, b backend) {
		ctx := context.Background()
		p, _ := (&Service{Store: b.store}).For("p_a")
		p.Save(ctx, withFindings(idA, day, "Dragapult ex",
			fnd("sequencing", "Mistake", "poor", "Draw before you commit"),
			fnd("prize-trade", "Worth examining", "poor", "Bench a Mega only when it attacks")))
		p.Save(ctx, withFindings(idB, day.Add(time.Hour), "Gardevoir ex",
			fnd("sequencing", "Mistake", "poor", "Gust before you attack"),
			fnd("none", "Strong play", "good", "Keep the gust for the knockout")))

		all, err := p.History(ctx, Filter{})
		if err != nil || len(all) != 4 {
			t.Fatalf("all history = %d, %v; want 4 (free-text notes not counted)", len(all), err)
		}
		// Newest game first, latest event first.
		if all[0].Game != idB || all[0].Event != 2 || all[3].Game != idA || all[3].Event != 1 {
			t.Errorf("order: %+v", all)
		}
		if r := all[0]; r.Turn != 2 || r.Seat != state.P1 || r.Matchup != "Mega Lucario ex vs Gardevoir ex" {
			t.Errorf("ref = %+v", r)
		}
		for _, tc := range []struct {
			f    Filter
			want []string // game:event
		}{
			{Filter{Category: "Sequencing"}, []string{idB + ":1", idA + ":1"}},
			{Filter{Verdict: "worth examining"}, []string{idA + ":2"}},
			{Filter{Matchup: "dragapult"}, []string{idA + ":2", idA + ":1"}},
			{Filter{Category: "sequencing", Matchup: "Gardevoir"}, []string{idB + ":1"}},
			{Filter{Category: "sequencing", Limit: 1}, []string{idB + ":1"}},
			{Filter{Category: "fetch"}, nil},
		} {
			got, err := p.History(ctx, tc.f)
			if err != nil {
				t.Fatal(err)
			}
			var ids []string
			for _, r := range got {
				ids = append(ids, fmt.Sprintf("%s:%d", r.Game, r.Event))
				if r.Game == "" || r.Event == 0 {
					t.Errorf("%+v: a finding without its game and move", tc.f)
				}
			}
			if strings.Join(ids, ",") != strings.Join(tc.want, ",") {
				t.Errorf("%+v = %v, want %v", tc.f, ids, tc.want)
			}
		}

		// A deleted game no longer contributes.
		if err := p.Delete(ctx, idB); err != nil {
			t.Fatal(err)
		}
		if got, _ := p.History(ctx, Filter{}); len(got) != 2 {
			t.Errorf("history after delete = %+v", got)
		}
		sum, _ := p.Summary(ctx)
		if strings.Contains(sum, "Gust before you attack") || strings.Contains(sum, "Gardevoir") {
			t.Errorf("summary still names the deleted game:\n%s", sum)
		}
	})
}

func TestSummary(t *testing.T) {
	ctx := context.Background()
	p, _ := (&Service{Store: DirStore{Root: t.TempDir()}}).For("p_a")
	if s, err := p.Summary(ctx); err != nil || s != "" {
		t.Fatalf("no games: %q, %v", s, err)
	}
	p.Save(ctx, saved(idC, day, 0, "x"))
	if s, err := p.Summary(ctx); err != nil || s != "" {
		t.Fatalf("no findings: %q, %v", s, err)
	}
	p.Save(ctx, withFindings(idA, day, "Dragapult ex",
		fnd("sequencing", "Mistake", "poor", "Draw before you commit"),
		fnd("sequencing", "Worth examining", "poor", "Draw before you commit"),
		fnd("dealt", "Dealt", "good", "Nothing to change"),
		fnd("prize-trade", "Mistake", "poor", "Bench a Mega only when it attacks")))
	p.Save(ctx, withFindings(idB, day.Add(time.Hour), "Gardevoir ex",
		fnd("sequencing", "Mistake", "poor", "Gust before you attack"),
		fnd("none", "Strong play", "good", "Keep the gust for the knockout")))
	s, err := p.Summary(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := `Findings recorded in 2 saved games: 6, of which 4 are things to work on.
Most frequent mistake categories:
- sequencing: 3 (Mega Lucario ex vs Dragapult ex 2; Mega Lucario ex vs Gardevoir ex 1)
- prize-trade: 1 (Mega Lucario ex vs Dragapult ex 1)
Most recent principles:
- Keep the gust for the knockout (Mega Lucario ex vs Gardevoir ex, turn 2)
- Gust before you attack (Mega Lucario ex vs Gardevoir ex, turn 1)
- Bench a Mega only when it attacks (Mega Lucario ex vs Dragapult ex, turn 4)
- Draw before you commit (Mega Lucario ex vs Dragapult ex, turn 2)`
	if s != want {
		t.Errorf("summary:\n%s\nwant:\n%s", s, want)
	}
}

func TestSummaryBounded(t *testing.T) {
	ctx := context.Background()
	p, _ := (&Service{Store: DirStore{Root: t.TempDir()}}).For("p_a")
	cats := []string{"perception", "arithmetic", "sequencing", "fetch", "resource", "prize-trade", "engine"}
	// 500 findings over 25 games and many matchups, with long principles.
	for g := range 25 {
		var fs []store.Finding
		for i := range 20 {
			fs = append(fs, fnd(cats[(g+i)%len(cats)], "Mistake", "poor", strings.Repeat(fmt.Sprintf("Principle %d-%d is long. ", g, i), 10)))
		}
		id := fmt.Sprintf("sg-20261101-%08x", g)
		if _, err := p.Save(ctx, withFindings(id, day.Add(time.Duration(g)*time.Minute), fmt.Sprintf("Deck number %d with a long archetype name", g), fs...)); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := p.History(ctx, Filter{Limit: 1000}); len(got) != 500 {
		t.Fatalf("history holds %d findings, want 500", len(got))
	}
	s, err := p.Summary(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n := len([]rune(s)); n == 0 || n > MaxSummary {
		t.Errorf("summary is %d characters, want 1..%d", n, MaxSummary)
	}
	if !strings.HasPrefix(s, "Findings recorded in 25 saved games: 500") || strings.HasSuffix(s, "\n") {
		t.Errorf("summary starts %q", s[:60])
	}
	for _, l := range strings.Split(s, "\n") {
		if strings.HasPrefix(l, "- ") && !strings.HasSuffix(l, ")") {
			t.Errorf("a line was cut: %q", l)
		}
	}
}
