// Package names replaces player names in free text: whole words only, so a
// name inside a longer word is left alone, and longest names first, so one
// name that contains another is replaced as a whole.
package names

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Replacement is one name and what it becomes.
type Replacement struct {
	Name, With string
}

// Replace replaces each name in text with its replacement, as a whole word
// (a possessive "'s" still matches). Longer names go first, and a
// replacement is never itself replaced again, so a name may map to itself
// to protect it from a shorter name it contains. Empty names are ignored.
func Replace(text string, rs []Replacement) string {
	if text == "" || len(rs) == 0 {
		return text
	}
	order := make([]int, len(rs))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return len(rs[order[a]].Name) > len(rs[order[b]].Name) })
	marks := make([]string, len(rs))
	for _, i := range order {
		if rs[i].Name == "" {
			continue
		}
		marks[i] = fmt.Sprintf("\x00%d\x00", i)
		text = replaceWord(text, rs[i].Name, marks[i])
	}
	for i, r := range rs {
		if marks[i] != "" {
			text = strings.ReplaceAll(text, marks[i], r.With)
		}
	}
	return text
}

// Contains reports whether name appears in text as a whole word.
func Contains(text, name string) bool {
	return name != "" && replaceWord(text, name, "\x00") != text
}

func replaceWord(text, word, with string) string {
	if word == "" {
		return text
	}
	var b strings.Builder
	done := 0 // text[:done] is written
	for from := 0; ; {
		j := strings.Index(text[from:], word)
		if j < 0 {
			b.WriteString(text[done:])
			return b.String()
		}
		i := from + j
		end := i + len(word)
		before, _ := utf8.DecodeLastRuneInString(text[:i])
		after, _ := utf8.DecodeRuneInString(text[end:])
		if (i == 0 || !wordRune(before)) && (end == len(text) || !wordRune(after)) {
			b.WriteString(text[done:i])
			b.WriteString(with)
			done, from = end, end
		} else {
			// Not a whole word: look again from the next rune, so a
			// match overlapping this one is still found.
			_, size := utf8.DecodeRuneInString(text[i:])
			from = i + size
		}
	}
}

func wordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }
