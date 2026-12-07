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

// arbitraryColour matches a Tailwind utility that writes a colour out by
// hand as an arbitrary value (bg-[#fff], text-[rgb(…)]): a copied colour,
// which the tokens forbid. Token references (bg-(--hp), bg-[var(--x)])
// are not matched.
var arbitraryColour = regexp.MustCompile(`\b(?:bg|text|border|ring|fill|stroke|outline|shadow|from|to|via)-\[(?:#|rgb|hsl|oklch)`)

// uiDir is the board's shadcn-svelte components, relative to this package.
var uiDir = filepath.Join("..", "..", "web", "src", "lib", "components", "ui")

// webSrc is the board's whole source: its own components carry Tailwind
// classes too once they are drawn from the ui components.
var webSrc = filepath.Join("..", "..", "web", "src")

// TestUIComponentsUseRolesOnly: no board source (the shadcn components
// and the board's own components alike) names a Tailwind palette colour
// or writes a colour as an arbitrary value; every colour class names a
// shadcn role or a Studio token.
func TestUIComponentsUseRolesOnly(t *testing.T) {
	files := 0
	err := filepath.WalkDir(webSrc, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || (filepath.Ext(p) != ".svelte" && filepath.Ext(p) != ".js") {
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
			for _, m := range arbitraryColour.FindAllString(line, -1) {
				t.Errorf("%s:%d: %s writes a colour by hand, not a role or token", p, i+1, m)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Fatal("found no source under web/src")
	}
}

// TestArbitraryColourFinder: the finder catches colours written as
// arbitrary values and leaves token references alone.
func TestArbitraryColourFinder(t *testing.T) {
	for _, bad := range []string{`bg-[#13285C]`, `text-[rgb(1,2,3)]`, `border-[hsl(0 0% 0%)]`, `hover:ring-[oklch(0.5 0 0)]`} {
		if !arbitraryColour.MatchString(bad) {
			t.Errorf("missed the hand-written colour in %s", bad)
		}
	}
	for _, good := range []string{`bg-(--hp)`, `bg-[var(--scrim)]`, `w-[264px]`, `text-[0.8rem]`, `border-l-4`} {
		if arbitraryColour.MatchString(good) {
			t.Errorf("flagged %s, which writes no colour", good)
		}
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
		// The interface's components (spec interface-restyle): menu items,
		// toggles, the number field, the slider's thumb (a 44px box with
		// its dot drawn inside), the dialog and sheet close buttons and the
		// sidebar's buttons.
		"dropdown-menu/dropdown-menu-item.svelte":          {"pointer-coarse:min-h-(--touch-target)"},
		"dropdown-menu/dropdown-menu-checkbox-item.svelte": {"pointer-coarse:min-h-(--touch-target)"},
		"dropdown-menu/dropdown-menu-radio-item.svelte":    {"pointer-coarse:min-h-(--touch-target)"},
		"dropdown-menu/dropdown-menu-sub-trigger.svelte":   {"pointer-coarse:min-h-(--touch-target)"},
		"toggle/toggle.svelte":                             {"pointer-coarse:min-h-(--touch-target) pointer-coarse:min-w-(--touch-target)"},
		"toggle-group/toggle-group-item.svelte":            {"pointer-coarse:min-h-(--touch-target) pointer-coarse:min-w-(--touch-target)"},
		"input/input.svelte":                               {"pointer-coarse:h-(--touch-target)"},
		"slider/slider.svelte":                             {"pointer-coarse:size-(--touch-target)", "pointer-coarse:before:bg-background"},
		"sidebar/sidebar-input.svelte":                     {"pointer-coarse:h-(--touch-target)"},
		"drawer/drawer-close.svelte":                       {"pointer-coarse:min-h-(--touch-target) pointer-coarse:min-w-(--touch-target)"},
		"dialog/dialog-content.svelte":                     {"pointer-coarse:size-(--touch-target)"},
		"sheet/sheet-content.svelte":                       {"pointer-coarse:size-(--touch-target)"},
		"sidebar/sidebar-menu-button.svelte":               {"pointer-coarse:min-h-(--touch-target)"},
		"sidebar/sidebar-menu-sub-button.svelte":           {"pointer-coarse:min-h-(--touch-target)"},
		"sidebar/sidebar-menu-action.svelte":               {"pointer-coarse:min-h-(--touch-target) pointer-coarse:min-w-(--touch-target)"},
		"sidebar/sidebar-group-action.svelte":              {"pointer-coarse:min-h-(--touch-target) pointer-coarse:min-w-(--touch-target)"},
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

// TestInputTouchSizeEveryType: the number field grows to the touch target
// for every type, not only file inputs (input.svelte draws the two in
// separate branches).
func TestInputTouchSizeEveryType(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(uiDir, "input", "input.svelte"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), "pointer-coarse:h-(--touch-target)"); n != 2 {
		t.Errorf("input.svelte sizes %d of its two branches for touch", n)
	}
}

// TestUIComponentsAreJS: the ten components the header uses are in the
// ui folder, one folder each, as JavaScript Svelte (no TypeScript).
func TestUIComponentsAreJS(t *testing.T) {
	for _, name := range []string{"breadcrumb", "select", "tabs", "switch", "badge", "button", "tooltip", "popover", "separator", "label",
		// The interface's components (spec interface-restyle) and the parts
		// the Sidebar pulls in.
		"dropdown-menu", "dialog", "drawer", "sheet", "toggle", "toggle-group", "button-group", "input", "item", "alert",
		"sonner", "slider", "scroll-area", "sidebar", "progress", "skeleton"} {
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

// TestUIComponentsFitTheBoard: the components that don't drop into the
// board as shipped (gotcha shadcn-svelte-component-traps) are fixed in the
// owned files. The toasts take the board's own theme, not mode-watcher,
// which is not installed; nothing writes a cookie or binds the Sidebar's
// Ctrl/Cmd+B; the drawer never scales the board behind it; the overlays
// dim with Studio's scrim; and the slider and progress bar take colours
// from their caller.
func TestUIComponentsFitTheBoard(t *testing.T) {
	read := func(rel string) string {
		b, err := os.ReadFile(filepath.Join(uiDir, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	pkg, err := os.ReadFile(filepath.Join("..", "..", "web", "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(pkg), "mode-watcher") {
		t.Error("web/package.json still lists mode-watcher")
	}
	err = filepath.WalkDir(webSrc, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, bad := range []string{"mode-watcher", "document.cookie", "handleShortcutKeydown", "SIDEBAR_KEYBOARD_SHORTCUT"} {
			if strings.Contains(string(b), bad) {
				t.Errorf("%s uses %s", p, bad)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if s := read("sonner/sonner.svelte"); !strings.Contains(s, "{theme}") || !strings.Contains(s, "var(--ui-popover)") {
		t.Error("sonner.svelte does not take its theme from its caller and its colours from the generated roles")
	}
	for _, f := range []string{"drawer/drawer.svelte", "drawer/drawer-nested.svelte"} {
		if !strings.Contains(read(f), "shouldScaleBackground = false") {
			t.Errorf("%s scales the board behind the drawer", f)
		}
	}
	for _, f := range []string{"dialog/dialog-overlay.svelte", "drawer/drawer-overlay.svelte", "sheet/sheet-overlay.svelte"} {
		if !strings.Contains(read(f), "bg-(--scrim)") {
			t.Errorf("%s does not dim with Studio's scrim", f)
		}
	}
	if s := read("slider/slider.svelte"); !strings.Contains(s, "{@render track?.()}") || !strings.Contains(s, "rangeClass") {
		t.Error("slider.svelte takes no track snippet or range colour from its caller")
	}
	if !strings.Contains(read("progress/progress.svelte"), "indicatorClass") {
		t.Error("progress.svelte takes no fill colour from its caller")
	}
}
