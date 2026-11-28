package game

import (
	"fmt"
	"strings"

	"github.com/nicholasjackson/tcgreplay/internal/store"
)

// FindingCategories are the review guide's finding categories, in the
// order its table lists them.
var FindingCategories = []string{
	"perception", "arithmetic", "sequencing", "fetch", "resource",
	"prize-trade", "engine", "dealt", "none",
}

// FindingVerdicts are the review guide's verdicts, best first.
var FindingVerdicts = []string{
	"Strong play", "Good", "Reasonable", "Worth examining", "Mistake", "Dealt",
}

// FindingDecisions and FindingOutcomes keep a decision apart from how it
// turned out.
var (
	FindingDecisions = []string{"good", "poor"}
	FindingOutcomes  = []string{"good", "bad"}
)

// pick returns the allowed value v matches, ignoring case and surrounding
// space, or an error naming field and the allowed values.
func pick(field, v string, allowed []string) (string, error) {
	t := strings.TrimSpace(v)
	for _, a := range allowed {
		if strings.EqualFold(t, a) {
			return a, nil
		}
	}
	if t == "" {
		return "", fmt.Errorf("finding needs a %s: one of %s", field, strings.Join(allowed, ", "))
	}
	return "", fmt.Errorf("unknown %s %q: use one of %s", field, v, strings.Join(allowed, ", "))
}

// CheckFinding validates f and returns it with its category, verdict,
// decision and outcome in their canonical spelling and its text trimmed.
// What happened and the principle are required; the better line may be
// empty (a strong play has none).
func CheckFinding(f store.Finding) (store.Finding, error) {
	var err error
	if f.Category, err = pick("category", f.Category, FindingCategories); err != nil {
		return f, err
	}
	if f.Verdict, err = pick("verdict", f.Verdict, FindingVerdicts); err != nil {
		return f, err
	}
	if f.Decision, err = pick("decision", f.Decision, FindingDecisions); err != nil {
		return f, err
	}
	if f.Outcome, err = pick("outcome", f.Outcome, FindingOutcomes); err != nil {
		return f, err
	}
	f.What = strings.TrimSpace(f.What)
	f.Better = strings.TrimSpace(f.Better)
	f.Principle = strings.TrimSpace(f.Principle)
	if f.What == "" {
		return f, fmt.Errorf("finding needs what happened in text")
	}
	if f.Principle == "" {
		return f, fmt.Errorf("finding needs a principle: one sentence to remember")
	}
	return f, nil
}

// FormatFinding is the note text shown for a finding, in the review
// guide's form:
//
//	Finding (<category>, verdict: <verdict>, decision: <d>, outcome: <o>): <what>. Better: <line>. Principle: <sentence>.
//
// The "Better" part is left out when there is no better line.
func FormatFinding(f store.Finding) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Finding (%s, verdict: %s, decision: %s, outcome: %s): %s", f.Category, f.Verdict, f.Decision, f.Outcome, sentence(f.What))
	if f.Better != "" {
		fmt.Fprintf(&b, " Better: %s", sentence(f.Better))
	}
	fmt.Fprintf(&b, " Principle: %s", sentence(f.Principle))
	return b.String()
}

// sentence ends s with a full stop unless it already ends a sentence.
func sentence(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || strings.HasSuffix(s, ".") || strings.HasSuffix(s, "!") || strings.HasSuffix(s, "?") {
		return s
	}
	return s + "."
}
