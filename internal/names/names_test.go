package names

import "testing"

func TestReplaceWholeWords(t *testing.T) {
	rs := []Replacement{{Name: "Bob", With: "Opponent"}}
	for in, want := range map[string]string{
		"Bob played Abra.":         "Opponent played Abra.",
		"Bob's Turn":               "Opponent's Turn",
		"on Bob's Budew, then Bob": "on Opponent's Budew, then Opponent",
		"Bobby and Bobcat":         "Bobby and Bobcat",
		"Bob2 and Bob_x and xBob":  "Bob2 and Bob_x and xBob",
		"Bobé is not Bob":          "Bobé is not Opponent",
		"(Bob), Bob. Bob-1":        "(Opponent), Opponent. Opponent-1",
		"bob is another case":      "bob is another case",
		"":                         "",
	} {
		if got := Replace(in, rs); got != want {
			t.Errorf("Replace(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestReplaceAfterRejectedMatch: a name that follows straight on from a
// rejected match of itself is inside the same word, so it stays.
func TestReplaceAfterRejectedMatch(t *testing.T) {
	rs := []Replacement{{Name: "Jo", With: "Opponent"}}
	for in, want := range map[string]string{
		"JoJo used Jo's Abra": "JoJo used Opponent's Abra",
		"BigJoJo":             "BigJoJo",
	} {
		if got := Replace(in, rs); got != want {
			t.Errorf("Replace(%q) = %q, want %q", in, got, want)
		}
	}
	if Contains("JoJo", "Jo") {
		t.Error(`Contains("JoJo", "Jo") = true, want false`)
	}
}

func TestReplaceLongestFirst(t *testing.T) {
	rs := []Replacement{{Name: "Nic", With: "A"}, {Name: "Nic Jackson", With: "B"}}
	if got := Replace("Nic Jackson beat Nic", rs); got != "B beat A" {
		t.Errorf("got %q, want %q", got, "B beat A")
	}
	// The order given does not matter.
	rs = []Replacement{{Name: "Nic Jackson", With: "B"}, {Name: "Nic", With: "A"}}
	if got := Replace("Nic Jackson beat Nic", rs); got != "B beat A" {
		t.Errorf("reordered: got %q, want %q", got, "B beat A")
	}
}

func TestReplaceProtectsSelfMapped(t *testing.T) {
	// The owner "Nic Jackson" maps to itself so the opponent "Nic" inside
	// it is never replaced.
	rs := []Replacement{{Name: "Nic", With: "Opponent"}, {Name: "Nic Jackson", With: "Nic Jackson"}}
	if got := Replace("Nic Jackson's Riolu hit Nic's Abra", rs); got != "Nic Jackson's Riolu hit Opponent's Abra" {
		t.Errorf("got %q", got)
	}
}

func TestReplaceNeverReplacesAReplacement(t *testing.T) {
	rs := []Replacement{{Name: "Bob", With: "Alice"}, {Name: "Alice", With: "Carol"}}
	if got := Replace("Bob and Alice", rs); got != "Alice and Carol" {
		t.Errorf("got %q, want %q", got, "Alice and Carol")
	}
	// A replacement holding the name itself is not replaced again.
	if got := Replace("Bo", []Replacement{{Name: "Bo", With: "Bo Bo"}}); got != "Bo Bo" {
		t.Errorf("got %q, want %q", got, "Bo Bo")
	}
}

func TestReplaceIgnoresEmpty(t *testing.T) {
	if got := Replace("Bob met Ann", []Replacement{{Name: "", With: "X"}, {Name: "Ann", With: "P"}}); got != "Bob met P" {
		t.Errorf("got %q", got)
	}
	if got := Replace("Bob", nil); got != "Bob" {
		t.Errorf("no replacements: got %q", got)
	}
}

func TestContains(t *testing.T) {
	for _, c := range []struct {
		text, name string
		want       bool
	}{
		{"LeDjo23's Turn", "LeDjo23", true},
		{"Bob drew a card.", "Bob", true},
		{"Bobby drew a card.", "Bob", false},
		{"the Bob2 line", "Bob", false},
		{"anything", "", false},
		{"", "Bob", false},
		{"bob", "Bob", false},
	} {
		if got := Contains(c.text, c.name); got != c.want {
			t.Errorf("Contains(%q, %q) = %v, want %v", c.text, c.name, got, c.want)
		}
	}
}
