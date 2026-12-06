package design

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// paletteClass matches a Tailwind utility that names a colour from
// Tailwind's own palette (text-white, bg-black/50, border-red-500 …)
// rather than a shadcn role. shadcn.css clears that palette, so such a
// class would paint nothing; it also copies a colour by hand, which the
// tokens forbid. transparent and current are not colours of their own.
var paletteClass = regexp.MustCompile(`(?:^|[\s"':!])(?:[-\w\[\]=/]+:)*(?:bg|text|border(?:-[trblxy])?|ring|ring-offset|fill|stroke|outline|shadow|divide|from|via|to|placeholder|caret|accent|decoration)-(?:white|black|(?:slate|gray|zinc|neutral|stone|red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose)-\d{2,3})(?:/\d+)?\b`)

// uiDir is the board's shadcn-svelte components, relative to this package.
var uiDir = filepath.Join("..", "..", "web", "src", "lib", "components", "ui")

// TestUIComponentsUseRolesOnly: no shadcn component in the board names a
// Tailwind palette colour; every colour class names a shadcn role.
func TestUIComponentsUseRolesOnly(t *testing.T) {
	files := 0
	err := filepath.WalkDir(uiDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".svelte" {
			return err
		}
		files++
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(b), "\n") {
			for _, m := range paletteClass.FindAllString(line, -1) {
				t.Errorf("%s:%d: %s names a Tailwind palette colour, not a shadcn role", p, i+1, strings.TrimSpace(m))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Fatal("found no components under web/src/lib/components/ui")
	}
}

// TestPaletteClassFinder: the finder catches palette colours under any
// variant and leaves role classes and transparent alone.
func TestPaletteClassFinder(t *testing.T) {
	for _, bad := range []string{`class="text-white"`, `"bg-black/50 p-2"`, `dark:hover:border-red-500`, `'ring-slate-900/20'`} {
		if !paletteClass.MatchString(bad) {
			t.Errorf("missed the palette colour in %s", bad)
		}
	}
	for _, good := range []string{`class="text-primary-foreground bg-primary/80"`, `bg-transparent border-transparent`, `text-destructive dark:bg-destructive/20`, `bg-foreground text-background`, `text-sm`} {
		if paletteClass.MatchString(good) {
			t.Errorf("flagged %s, which names only roles", good)
		}
	}
}

// TestUIComponentsTouchSize: under a coarse pointer, Button, the Tabs
// trigger and the Select trigger (and its items) grow to the design's
// touch target, and the icon buttons widen to it too; a mouse keeps
// shadcn's own sizes, which these classes do not touch.
func TestUIComponentsTouchSize(t *testing.T) {
	for file, want := range map[string][]string{
		"button/button.svelte":         {"pointer-coarse:min-h-(--touch-target)", `icon: "size-8 pointer-coarse:min-w-(--touch-target)"`, `"icon-xs": "size-6 pointer-coarse:min-w-(--touch-target)`, `"icon-sm": "size-7 pointer-coarse:min-w-(--touch-target)`, `"icon-lg": "size-9 pointer-coarse:min-w-(--touch-target)"`},
		"tabs/tabs-trigger.svelte":     {"pointer-coarse:min-h-(--touch-target)"},
		"tabs/tabs-list.svelte":        {"pointer-coarse:group-data-horizontal/tabs:h-auto"},
		"select/select-trigger.svelte": {"pointer-coarse:min-h-(--touch-target)"},
		"select/select-item.svelte":    {"pointer-coarse:min-h-(--touch-target)"},
		"switch/switch.svelte":         {"pointer-coarse:min-h-(--touch-target)", "pointer-coarse:min-w-(--touch-target)", "pointer-coarse:bg-clip-content"},
	} {
		b, err := os.ReadFile(filepath.Join(uiDir, filepath.FromSlash(file)))
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range want {
			if !strings.Contains(string(b), w) {
				t.Errorf("%s lacks %s", file, w)
			}
		}
	}
}

// TestUIComponentsAreJS: the ten components the header uses are in the
// ui folder, one folder each, as JavaScript Svelte (no TypeScript).
func TestUIComponentsAreJS(t *testing.T) {
	for _, name := range []string{"breadcrumb", "select", "tabs", "switch", "badge", "button", "tooltip", "popover", "separator", "label"} {
		dir := filepath.Join(uiDir, name)
		if _, err := os.Stat(filepath.Join(dir, "index.js")); err != nil {
			t.Errorf("%s has no index.js: %v", name, err)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			b, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			if filepath.Ext(e.Name()) == ".ts" || strings.Contains(string(b), `lang="ts"`) {
				t.Errorf("%s/%s is TypeScript", name, e.Name())
			}
		}
	}
}
