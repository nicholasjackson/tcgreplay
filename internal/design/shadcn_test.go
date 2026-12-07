package design

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// designRoles is the mapping table of design shadcn-duo/design.md
// ("shadcn foundation"), hand-copied: each shadcn role and the Studio
// token it takes in the interface and inside the mat scope (empty: it
// keeps its interface token there). The mat column follows the design's
// mat table (card ← zone, secondary ← chip, foreground and
// muted-foreground ← mat text and muted, primary ← End turn's accent) and
// the plan's choices for the roles the design leaves out on the mat.
var designRoles = []struct{ name, value, mat string }{
	{"background", "{bg}", "{mat-surface}"},
	{"foreground", "{ink}", "{mat-ink}"},
	{"card", "{panel}", "{mat-zone}"},
	{"card-foreground", "{ink}", "{mat-ink}"},
	{"popover", "{panel-raised}", "{mat-zone}"},
	{"popover-foreground", "{ink}", "{mat-ink}"},
	{"primary", "{primary}", "{accent}"},
	{"primary-foreground", "{on-primary}", "{on-accent}"},
	{"secondary", "{panel-sunk}", "{mat-chip}"},
	{"secondary-foreground", "{ink}", "{mat-ink}"},
	{"muted", "{panel-sunk}", "{mat-chip}"},
	{"muted-foreground", "{muted}", "{mat-muted}"},
	{"accent", "{hover}", "{mat-chip}"},
	{"accent-foreground", "{ink}", "{mat-ink}"},
	{"destructive", "{danger}", "{damage-ink}"},
	{"border", "{line}", "{mat-slot-line}"},
	{"input", "{control-line}", "{mat-slot-line}"},
	{"ring", "{brand-cyan}", ""},
	// The Sidebar's roles (the timeline panel), from the interface's panel
	// and the mat's zone, as the other surface roles.
	{"sidebar", "{panel}", "{mat-zone}"},
	{"sidebar-foreground", "{ink}", "{mat-ink}"},
	{"sidebar-border", "{line}", "{mat-slot-line}"},
	{"sidebar-accent", "{hover}", "{mat-chip}"},
	{"sidebar-accent-foreground", "{ink}", "{mat-ink}"},
	{"sidebar-primary", "{primary}", "{accent}"},
	{"sidebar-primary-foreground", "{on-primary}", "{on-accent}"},
	{"sidebar-ring", "{brand-cyan}", ""},
	{"radius", "calc(var(--radius-s) + 2px)", ""},
}

// TestShadcnMatchesDesign: every role of the design's table is in the
// token source with the token the table names, in the interface and in
// the mat scope, and the generated stylesheet writes each as a var()
// reference to that token in the right block.
func TestShadcnMatchesDesign(t *testing.T) {
	tok, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if tok.Shadcn.Scope != "mat" {
		t.Fatalf("the mat scope is %q, want mat", tok.Shadcn.Scope)
	}
	got := map[string]Role{}
	for _, r := range tok.Shadcn.Roles {
		got[r.Name] = r
	}
	if len(got) != len(designRoles) {
		t.Errorf("tokens.json has %d shadcn roles, the design's table %d", len(got), len(designRoles))
	}
	css := string(tok.ShadcnCSS())
	root, scope := block(t, css, ":root, [data-theme], [data-mat] {"), block(t, css, "[data-scope='mat'] {")
	for _, want := range designRoles {
		r, ok := got[want.name]
		if !ok {
			t.Errorf("role %s is missing", want.name)
			continue
		}
		if r.Value != want.value || r.Mat != want.mat {
			t.Errorf("role %s is %q / mat %q, want %q / mat %q", want.name, r.Value, r.Mat, want.value, want.mat)
		}
		if line := "--ui-" + want.name + ": " + cssRef(want.value) + ";"; !strings.Contains(root, line) {
			t.Errorf("the interface block lacks %q", line)
		}
		if want.mat != "" {
			if line := "--ui-" + want.name + ": " + cssRef(want.mat) + ";"; !strings.Contains(scope, line) {
				t.Errorf("the mat scope lacks %q", line)
			}
		} else if strings.Contains(scope, "--ui-"+want.name+":") {
			t.Errorf("the mat scope repoints %s, which keeps its interface token", want.name)
		}
		if want.name != "radius" && !strings.Contains(css, "--color-"+want.name+": var(--ui-"+want.name+");") {
			t.Errorf("Tailwind's theme does not map --color-%s onto --ui-%s", want.name, want.name)
		}
	}
	for _, line := range []string{"--radius-sm: calc(var(--ui-radius) - 4px);", "--radius-md: calc(var(--ui-radius) - 2px);", "--radius-lg: var(--ui-radius);", "--radius-xl: calc(var(--ui-radius) + 4px);"} {
		if !strings.Contains(css, line) {
			t.Errorf("Tailwind's theme lacks %q", line)
		}
	}
	if !strings.Contains(css, "@custom-variant dark (&:where([data-theme=dark], [data-theme=dark] *, [data-scope=mat], [data-scope=mat] *));") {
		t.Error("the dark variant does not cover the dark interface and the mat scope")
	}
}

// cssRef writes a role value the way the generator does.
func cssRef(v string) string {
	if m := ref.FindStringSubmatch(v); m != nil {
		return "var(--" + m[1] + ")"
	}
	return v
}

// block returns the body of the rule that opens with head.
func block(t *testing.T, css, head string) string {
	t.Helper()
	i := strings.Index(css, head)
	if i < 0 {
		t.Fatalf("no %q block in shadcn.css", head)
	}
	body := css[i+len(head):]
	return body[:strings.Index(body, "}")]
}

var (
	declRe   = regexp.MustCompile(`(?m)^\s*(--[-\w*]+):\s*([^;]+);`)
	onlyRef  = regexp.MustCompile(`^var\(--[-\w]+\)$`)
	calcRef  = regexp.MustCompile(`^calc\(var\(--[-\w]+\) [-+] \d+px\)$`)
	themeAt  = regexp.MustCompile(`(?s)@theme inline \{(.*?)\n\}`)
	allowedT = regexp.MustCompile(`^--(?:color-[-\w]+|radius-(?:sm|md|lg|xl))$`)
)

// TestShadcnReferencesOnly: the committed shadcn.css holds no colour of
// its own. Every declaration is a var(--token) reference or a calc over
// one, Tailwind's own palette is cleared, and nothing outside Tailwind's
// theme declares anything but a --ui-* role, so Studio's --muted, --accent
// and --primary keep their meaning on the board and the website.
func TestShadcnReferencesOnly(t *testing.T) {
	b, err := os.ReadFile("shadcn.css")
	if err != nil {
		t.Fatal(err)
	}
	css := comment.ReplaceAllString(string(b), "")
	if h := hexColour.FindString(css); h != "" {
		t.Errorf("shadcn.css holds the colour %s", h)
	}
	if colourFn.MatchString(css) {
		t.Error("shadcn.css holds a colour function")
	}
	// Words inside a reference are token names (brand-cyan), not colours.
	for _, w := range wordRe.FindAllString(varCall.ReplaceAllString(css, "var()"), -1) {
		if namedColours[strings.ToLower(w)] {
			t.Errorf("shadcn.css holds the named colour %s", w)
		}
	}
	theme := themeAt.FindStringSubmatch(css)
	if theme == nil {
		t.Fatal("shadcn.css has no @theme inline block")
	}
	if !strings.Contains(theme[1], "--color-*: initial;") {
		t.Error("Tailwind's colour palette is not cleared")
	}
	n := 0
	for _, m := range declRe.FindAllStringSubmatch(css, -1) {
		name, v := m[1], strings.TrimSpace(m[2])
		if name == "--color-*" {
			continue
		}
		n++
		if !onlyRef.MatchString(v) && !calcRef.MatchString(v) {
			t.Errorf("%s is %q, not a var(--token) reference", name, v)
		}
		inTheme := strings.Contains(theme[1], m[0])
		if inTheme && !allowedT.MatchString(name) {
			t.Errorf("Tailwind's theme declares %s", name)
		}
		if !inTheme && !strings.HasPrefix(name, "--ui-") {
			t.Errorf("shadcn.css declares %s outside Tailwind's theme: only --ui-* roles may be", name)
		}
	}
	if n == 0 {
		t.Fatal("found no declarations in shadcn.css")
	}
	studio, err := os.ReadFile("tokens.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"muted", "accent", "primary"} {
		if !strings.Contains(string(studio), "\n  --"+name+": ") {
			t.Errorf("tokens.css no longer defines Studio's --%s", name)
		}
	}
}

// TestShadcnFollowsTokens: a role holds only a reference, so changing the
// Studio token behind it changes the role with no other edit. Here the
// panel colour is changed in a parsed copy of the source: the card role,
// followed through its reference, takes the new colour in both themes,
// while the generated shadcn.css is unchanged (it never held the colour).
func TestShadcnFollowsTokens(t *testing.T) {
	tok, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	before := string(tok.ShadcnCSS())
	for i, c := range tok.Color.Tokens {
		if c.Name == "panel" {
			tok.Color.Tokens[i].Value = json.RawMessage(`"#123456"`)
		}
	}
	for _, theme := range tok.Color.Themes {
		got, err := roleValue(tok, "card", theme, "", false)
		if err != nil {
			t.Fatal(err)
		}
		if got != "#123456" {
			t.Errorf("card under %s is %s after panel became #123456", theme, got)
		}
	}
	if !strings.Contains(string(tok.CSS()), "--panel: #123456;") {
		t.Error("the edited panel colour did not reach tokens.css")
	}
	if string(tok.ShadcnCSS()) != before {
		t.Error("shadcn.css changed with a token's value: it holds a copy, not a reference")
	}
	// Inside the mat scope the card follows the mat: each mat's zone.
	for _, mat := range tok.Mats.Sets {
		got, err := roleValue(tok, "card", "dark", mat, true)
		if err != nil {
			t.Fatal(err)
		}
		want, err := tok.Resolve(mat+"-zone", "dark", mat)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("card in the mat scope on %s is %s, want the %s zone %s", mat, got, mat, want)
		}
	}
}

// roleValue resolves a shadcn role's colour under a theme and mat, in the
// interface or inside the mat scope, following its token reference.
func roleValue(tok Tokens, name, theme, mat string, scoped bool) (string, error) {
	for _, r := range tok.Shadcn.Roles {
		if r.Name != name {
			continue
		}
		v := r.Value
		if scoped && r.Mat != "" {
			v = r.Mat
		}
		m := ref.FindStringSubmatch(v)
		if m == nil {
			return v, nil
		}
		return tok.Resolve(m[1], theme, mat)
	}
	return "", os.ErrNotExist
}

// TestParseRejectsRoles: the shadcn section refuses a repeated or unnamed
// role, a role or mat value naming an unknown token, and a role holding a
// colour of its own.
func TestParseRejectsRoles(t *testing.T) {
	const head = `{"color":{"themes":["light"],"default":"light","tokens":[{"name":"ink","value":"#000"},{"name":"radius-s","value":"6px"}]},"shadcn":{"scope":"mat","roles":`
	for name, roles := range map[string]string{
		"repeated role":     `[{"name":"foreground","value":"{ink}"},{"name":"foreground","value":"{ink}"}]`,
		"unnamed role":      `[{"value":"{ink}"}]`,
		"no value":          `[{"name":"foreground"}]`,
		"unknown token":     `[{"name":"foreground","value":"{nope}"}]`,
		"unknown mat token": `[{"name":"foreground","value":"{ink}","mat":"{nope}"}]`,
		"unknown var":       `[{"name":"radius","value":"calc(var(--nope) + 2px)"}]`,
		"colour of its own": `[{"name":"foreground","value":"#FFFFFF"}]`,
		"colour in a calc":  `[{"name":"foreground","value":"color-mix(in srgb, var(--ink), #fff)"}]`,
		"mat colour":        `[{"name":"foreground","value":"{ink}","mat":"white"}]`,
	} {
		if _, err := Parse([]byte(head + roles + `}}`)); err == nil {
			t.Errorf("%s: parsed without error", name)
		}
	}
	if _, err := Parse([]byte(head + `[{"name":"foreground","value":"{ink}","mat":"{ink}"},{"name":"radius","value":"calc(var(--radius-s) + 2px)"}]}}`)); err != nil {
		t.Errorf("a valid shadcn section was refused: %v", err)
	}
	if _, err := Parse([]byte(`{"color":{"themes":["light"],"default":"light","tokens":[{"name":"ink","value":"#000"}]},"shadcn":{"roles":[{"name":"foreground","value":"{ink}"}]}}`)); err == nil {
		t.Error("a shadcn section with roles and no scope parsed without error")
	}
}
