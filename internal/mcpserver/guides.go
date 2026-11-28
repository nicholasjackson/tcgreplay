package mcpserver

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nicholasjackson/tcgreplay/internal/guides"
)

// GuideArg names the guide to read.
type GuideArg struct {
	Name string `json:"name,omitempty" jsonschema:"guide to read; omit to list the guides"`
}

// guideEntry is one line of the guide list.
type guideEntry struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// registerGuides adds the guide tool and one prompt per guide. The tool is
// registered with mcp.AddTool
// rather than add: a guide is compiled-in text, so reading one needs no
// game, and in hosted mode must not take a place or be refused as busy (see
// bind).
func (s *Server) registerGuides(srv *mcp.Server) {
	mcp.AddTool(srv, s.tool("guide", "Read a coaching guide", guideToolDescription()), func(ctx context.Context, req *mcp.CallToolRequest, in GuideArg) (*mcp.CallToolResult, any, error) {
		if in.Name == "" {
			var list []guideEntry
			for _, g := range guides.List() {
				list = append(list, guideEntry{Name: g.Name, Description: g.Description})
			}
			return out(list)
		}
		g, err := guides.Get(in.Name)
		if err != nil {
			return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil, nil
		}
		return out(g.Text + s.historyFor(ctx, req, g.Name))
	})
	// Each guide is also a prompt, for clients that offer server prompts as
	// commands. Choosing one gives exactly the text the guide tool returns.
	for _, g := range guides.List() {
		srv.AddPrompt(&mcp.Prompt{Name: g.Name, Description: g.Description}, func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
			return &mcp.GetPromptResult{
				Description: g.Description,
				Messages:    []*mcp.PromptMessage{{Role: "user", Content: &mcp.TextContent{Text: g.Text}}},
			}, nil
		})
	}
}

// guideToolDescription says when to use each guide, built from the guide
// list. Some clients (ChatGPT) choose an app from its tool descriptions and
// pay little heed to the server instructions, so the description has to
// carry each guide's trigger itself.
func guideToolDescription() string {
	var b strings.Builder
	b.WriteString("Use this when the player wants Pokémon TCG coaching on the playmat: read the matching guide (pass its name) before starting its workflow, even if the player does not mention TCG Replay; call with no name to list them. Do not use it for card text (card_text).")
	for _, g := range guides.List() {
		fmt.Fprintf(&b, " %s: %s", g.Name, g.Description)
	}
	return b.String()
}

// guideInstructions is the instructions' guide block: one line per guide,
// built from the guide list so it cannot drift from it.
func guideInstructions() string {
	var b strings.Builder
	b.WriteString("\n- Coaching workflows have guides. Before starting one, read its guide with the guide tool (pass its name):")
	for _, g := range guides.List() {
		b.WriteString("\n  - " + g.Name + ": " + g.Description)
	}
	return b.String()
}

// summaryGuides are the guides that end with the player's history: the
// review and the drills built on past mistakes.
var summaryGuides = map[string]bool{"review-game": true, "replay-drill": true, "before-you-move": true}

// historyHeading opens the player's history at the end of a guide.
const historyHeading = "\n\n## This player's history\n\n"

// historyFor is what follows guide name's text for the player req acts
// for: their summary under historyHeading, or "" when the guide takes
// none, there are no saved games, the player has no findings, or the
// summary cannot be read (the guide alone is still useful). The static
// prompts never call it.
func (s *Server) historyFor(ctx context.Context, req *mcp.CallToolRequest, name string) string {
	if s.SavedGames == nil || !summaryGuides[name] {
		return ""
	}
	var extra *mcp.RequestExtra
	if req != nil {
		extra = req.Extra
	}
	p, err := s.SavedGames(ctx, extra)
	if err != nil {
		return ""
	}
	sum, err := p.Summary(ctx)
	if err != nil || sum == "" {
		return ""
	}
	return historyHeading + sum
}
