package savedgames

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/nicholasjackson/tcgreplay/internal/game"
	"github.com/nicholasjackson/tcgreplay/internal/state"
	"github.com/nicholasjackson/tcgreplay/internal/store"
)

// MaxSummary caps the summary's length in characters.
const MaxSummary = 2000

// DefaultHistoryLimit is how many findings History returns when the
// filter sets no limit.
const DefaultHistoryLimit = 50

// FindingRef is one structured finding in a saved game: which game, the
// event it is on, that event's turn and seat, the game's matchup and the
// finding itself.
type FindingRef struct {
	Game    string     `json:"game"`
	Event   int        `json:"event"`
	Turn    int        `json:"turn"`
	Seat    state.Seat `json:"seat,omitempty"`
	Matchup string     `json:"matchup,omitempty"`
	store.Finding
}

// Filter narrows History: a category and a verdict match exactly (ignoring
// case), a matchup matches any part of the game's matchup (ignoring case);
// empty matches everything. Limit caps the results (DefaultHistoryLimit
// when 0).
type Filter struct {
	Category, Verdict, Matchup string
	Limit                      int
}

// matchup names a game's decks, the player's first: "Mega Lucario ex vs
// Dragapult ex". A side without a label is "?".
func matchup(owner state.Seat, labels map[state.Seat]string) string {
	label := func(s state.Seat) string {
		if l := labels[s]; l != "" {
			return l
		}
		return "?"
	}
	return label(owner) + " vs " + label(owner.Other())
}

// indexOf is a saved game's index entry, with its structured findings in
// event order. Notes without a finding (free text) are not counted.
func indexOf(sg game.SavedGame) indexEntry {
	e := indexEntry{Entry: entryOf(sg)}
	m := matchup(sg.Owner, sg.Labels)
	for _, a := range sg.Log.Annotations {
		if a.Finding == nil {
			continue
		}
		r := FindingRef{Game: sg.ID, Event: a.Event, Matchup: m, Finding: *a.Finding}
		if a.Event >= 1 && a.Event <= len(sg.Log.Events) {
			ev := sg.Log.Events[a.Event-1]
			r.Turn, r.Seat = ev.Turn, ev.Seat
		}
		e.Refs = append(e.Refs, r)
	}
	slices.SortStableFunc(e.Refs, func(a, b FindingRef) int { return a.Event - b.Event })
	return e
}

// refs returns every finding of the player, newest game first and, within
// a game, latest event first.
func (p *Games) refs(ctx context.Context) ([]FindingRef, int, error) {
	mu := p.s.lock(p.key)
	mu.Lock()
	defer mu.Unlock()
	idx, err := p.index(ctx)
	if err != nil {
		return nil, 0, err
	}
	var out []FindingRef
	games := 0
	for _, g := range sorted(idx.Games) {
		if len(g.Refs) > 0 {
			games++
		}
		for i := len(g.Refs) - 1; i >= 0; i-- {
			out = append(out, g.Refs[i])
		}
	}
	return out, games, nil
}

// History returns the findings that match f, newest first.
func (p *Games) History(ctx context.Context, f Filter) ([]FindingRef, error) {
	all, _, err := p.refs(ctx)
	if err != nil {
		return nil, err
	}
	limit := f.Limit
	if limit <= 0 {
		limit = DefaultHistoryLimit
	}
	out := []FindingRef{}
	for _, r := range all {
		if f.Category != "" && !strings.EqualFold(r.Category, strings.TrimSpace(f.Category)) {
			continue
		}
		if f.Verdict != "" && !strings.EqualFold(r.Verdict, strings.TrimSpace(f.Verdict)) {
			continue
		}
		if f.Matchup != "" && !strings.Contains(strings.ToLower(r.Matchup), strings.ToLower(strings.TrimSpace(f.Matchup))) {
			continue
		}
		out = append(out, r)
		if len(out) == limit {
			break
		}
	}
	return out, nil
}

// problem reports whether r records something to work on: a poor decision,
// or a verdict of Mistake or Worth examining, in a category that is not
// "dealt" (variance) or "none" (sound).
func problem(r FindingRef) bool {
	if r.Category == "dealt" || r.Category == "none" {
		return false
	}
	return r.Decision == "poor" || r.Verdict == "Mistake" || r.Verdict == "Worth examining"
}

// Summary is the player's summary for a review or drill: the categories
// they get wrong most often, each with its count and the matchups it comes
// up in most, then their five most recent principles (leaving out those of
// findings that were dealt, not decided). It is "" for a
// player with no findings, and cut on a line boundary to MaxSummary
// characters.
func (p *Games) Summary(ctx context.Context) (string, error) {
	all, games, err := p.refs(ctx)
	if err != nil || len(all) == 0 {
		return "", err
	}
	type cat struct {
		name     string
		n        int
		matchups map[string]int
	}
	cats := map[string]*cat{}
	var problems int
	for _, r := range all {
		if !problem(r) {
			continue
		}
		problems++
		c := cats[r.Category]
		if c == nil {
			c = &cat{name: r.Category, matchups: map[string]int{}}
			cats[r.Category] = c
		}
		c.n++
		c.matchups[r.Matchup]++
	}
	ranked := make([]*cat, 0, len(cats))
	for _, c := range cats {
		ranked = append(ranked, c)
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].n != ranked[j].n {
			return ranked[i].n > ranked[j].n
		}
		return ranked[i].name < ranked[j].name
	})

	var lines []string
	lines = append(lines, fmt.Sprintf("Findings recorded in %s: %d, of which %d are things to work on.", plural(games, "saved game"), len(all), problems))
	if len(ranked) > 0 {
		lines = append(lines, "Most frequent mistake categories:")
		for _, c := range ranked {
			type mc struct {
				m string
				n int
			}
			var ms []mc
			for m, n := range c.matchups {
				ms = append(ms, mc{m, n})
			}
			sort.Slice(ms, func(i, j int) bool {
				if ms[i].n != ms[j].n {
					return ms[i].n > ms[j].n
				}
				return ms[i].m < ms[j].m
			})
			var parts []string
			for i, x := range ms {
				if i == 2 {
					break
				}
				parts = append(parts, fmt.Sprintf("%s %d", x.m, x.n))
			}
			lines = append(lines, fmt.Sprintf("- %s: %d (%s)", c.name, c.n, strings.Join(parts, "; ")))
		}
	}
	var principles []string
	seen := map[string]bool{}
	for _, r := range all {
		k := strings.ToLower(r.Principle)
		if r.Principle == "" || r.Category == "dealt" || seen[k] {
			continue
		}
		seen[k] = true
		principles = append(principles, fmt.Sprintf("- %s (%s, turn %d)", r.Principle, r.Matchup, r.Turn))
		if len(principles) == 5 {
			break
		}
	}
	if len(principles) > 0 {
		lines = append(lines, "Most recent principles:")
		lines = append(lines, principles...)
	}
	return clip(lines, MaxSummary), nil
}

// clip joins lines with newlines, dropping whole lines from the end so the
// result is at most max characters; a single line longer than max is cut.
func clip(lines []string, max int) string {
	var b strings.Builder
	n := 0
	for i, l := range lines {
		add := len([]rune(l))
		if i > 0 {
			add++
		}
		if n+add > max {
			if i == 0 {
				return string([]rune(l)[:max])
			}
			break
		}
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(l)
		n += add
	}
	return b.String()
}

func plural(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}
