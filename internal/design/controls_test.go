package design

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// drawnControl matches a control the board would draw for itself rather
// than take from the component library (web/src/lib/components/ui): a
// raw <button>, <select>, <textarea> or <input>, or an element given a
// control's role. A tag that spreads a ui component's props
// (<button {...props}>, inside a component's child snippet) is the
// component's own element, so it is not matched.
var drawnControl = regexp.MustCompile(`<(?:button|select|textarea|input)\b(?:\s+\{\.\.\.props\})?|\brole="(?:button|checkbox|switch|slider|combobox|textbox|separator|radio|tab|menuitem|option)"`)

// controlAllowed lists the controls the board keeps drawing itself, by
// file and a piece of the element that tells it apart, each with the
// reason the design keeps it.
var controlAllowed = []struct{ file, near, why string }{
	{"Card.svelte", `role="button"`, "a card is the board's own picture, not a library control"},
	{"Side.svelte", `class="pip"`, "the prize pips are drawn as the mat's pips"},
	{"Side.svelte", `class="pile`, "the landscape mat's card piles: a pile of cards that opens and takes drops"},
	{"Side.svelte", `class="discard-top"`, "the landscape mat's discard pile: its top card, opening the pile"},
	{"PlayerBar.svelte", `class="discard-top"`, "the tablet upright player bar's discard pile: its top card, opening the pile and taking drops"},
	{"App.svelte", `class="grip"`, "the timeline's resize handle, a focusable separator"},
}

// drawnIcon matches an icon drawn by hand in the markup: the board's icons
// are Lucide's (@lucide/svelte), shadcn's set.
var drawnIcon = regexp.MustCompile(`<svg\b`)

// TestBoardDrawsNoControlsOfItsOwn: outside the component library, the
// board's own components draw no button, select, text field or checkbox,
// apart from the allowed list above, and no icon of their own.
func TestBoardDrawsNoControlsOfItsOwn(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(webSrc, "components", "*.svelte"))
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, filepath.Join(webSrc, "App.svelte"))
	used := map[int]bool{}
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		src := stripComments(string(b))
		for _, loc := range drawnIcon.FindAllStringIndex(src, -1) {
			t.Errorf("%s:%d: draws an icon by hand; use a Lucide icon", p, strings.Count(src[:loc[0]], "\n")+1)
		}
		for _, loc := range drawnControl.FindAllStringIndex(src, -1) {
			m := src[loc[0]:loc[1]]
			if strings.HasSuffix(m, "{...props}") || strings.Contains(src[loc[0]:min(len(src), loc[0]+40)], `type="hidden"`) {
				continue
			}
			el := element(src, loc[0])
			ok := false
			for i, a := range controlAllowed {
				if a.file == filepath.Base(p) && strings.Contains(el, a.near) {
					ok, used[i] = true, true
					break
				}
			}
			if !ok {
				line := strings.Count(src[:loc[0]], "\n") + 1
				t.Errorf("%s:%d: %s draws a control of its own; use a component from web/src/lib/components/ui", p, line, m)
			}
		}
	}
	for i, a := range controlAllowed {
		if !used[i] {
			t.Errorf("allowed control %s in %s is gone: remove it from controlAllowed", a.near, a.file)
		}
	}
}

// element is the opening tag around offset i: from the last '<' before it
// to the next '>' after it that closes the tag.
func element(src string, i int) string {
	start := strings.LastIndex(src[:i+1], "<")
	if start < 0 {
		start = i
	}
	end := strings.Index(src[i:], ">")
	if end < 0 {
		return src[start:]
	}
	return src[start : i+end+1]
}

// stripComments blanks out HTML comments, keeping line numbers, so a
// comment that names a <button> is not taken for one.
func stripComments(s string) string {
	re := regexp.MustCompile(`(?s)<!--.*?-->`)
	return re.ReplaceAllStringFunc(s, func(c string) string {
		return strings.Repeat("\n", strings.Count(c, "\n"))
	})
}

// TestDrawnControlFinder: the finder catches raw controls and roles, and
// leaves a ui component's own element alone.
func TestDrawnControlFinder(t *testing.T) {
	for _, bad := range []string{`<button class="x">`, `<select>`, `<textarea rows="3">`, `<input type="text">`, `<div role="button" tabindex="0">`, `<span role="checkbox">`} {
		if m := drawnControl.FindString(bad); m == "" || strings.HasSuffix(m, "{...props}") {
			t.Errorf("missed the drawn control in %s", bad)
		}
	}
	for _, good := range []string{`<Button variant="ghost">`, `<Textarea />`, `<button {...props} onclick={go}>`, `<Input value={n} />`} {
		if m := drawnControl.FindString(good); m != "" && !strings.HasSuffix(m, "{...props}") {
			t.Errorf("flagged %s, a library component", good)
		}
	}
}
