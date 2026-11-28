// Package mcpserver exposes the playmat to Claude as MCP tools.
package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nicholasjackson/tcgreplay/internal/game"
	"github.com/nicholasjackson/tcgreplay/internal/savedgames"
	"github.com/nicholasjackson/tcgreplay/internal/state"
	"github.com/nicholasjackson/tcgreplay/internal/store"
)

// Server binds MCP tools to a game manager.
type Server struct {
	M *game.Manager
	// ClaudeSeat is the seat Claude plays in play mode.
	ClaudeSeat state.Seat
	// HumanSeat is the player's seat, used by the coach view.
	HumanSeat state.Seat
	Version   string
	// BoardURL is the board's address in hosted mode. When set, the results
	// of the game-opening tools carry it as a "board" link and the server
	// instructions ask the assistant to share it. Empty on the desktop.
	BoardURL string
	// Resolve, if set (hosted mode), picks the game manager and board link
	// each tool call acts on: the caller's own, found from the request's
	// token. An error refuses the call with its message. Nil (the desktop)
	// means M and BoardURL for every call.
	Resolve func(ctx context.Context, extra *mcp.RequestExtra) (m *game.Manager, board string, err error)
	// ResolveQuiet, if set, is used in place of Resolve by wait_for_turn,
	// so that waiting is not activity on the game. Nil falls back to
	// Resolve.
	ResolveQuiet func(ctx context.Context, extra *mcp.RequestExtra) (m *game.Manager, board string, err error)
	// Account, if set (hosted mode), returns the ID of the account a
	// request acts for, read from the request's token on every call; an
	// error refuses the call with its message. It is what get_account
	// answers. Nil (the desktop) means get_account is not offered.
	Account func(ctx context.Context, extra *mcp.RequestExtra) (id string, err error)
	// ReportImport, if set (hosted mode with the shared store), saves a
	// battle log that failed to import, for the maintainer, once the
	// player has agreed, and returns the saved report's ID. A failed
	// import_log then says how to offer it. Nil (the desktop) means
	// report_import is not offered.
	ReportImport func(ctx context.Context, extra *mcp.RequestExtra, r ImportReport) (id string, err error)
	// SavedGames, if set, returns the saved games of the player a request
	// acts for (hosted: the signed-in account's; desktop: the local
	// player's). When set, the saved-game tools are offered and recording
	// a finding saves the game. Nil means no saved games.
	SavedGames func(ctx context.Context, extra *mcp.RequestExtra) (savedgames.Player, error)
}

const actor = state.ActorClaude

// MCP builds the MCP server with every tool registered.
func (s *Server) MCP() *mcp.Server {
	if s.ClaudeSeat == "" {
		s.ClaudeSeat = state.P2
	}
	if s.HumanSeat == "" {
		s.HumanSeat = s.ClaudeSeat.Other()
	}
	srv := mcp.NewServer(&mcp.Implementation{Name: "tcgreplay", Version: s.Version}, &mcp.ServerOptions{
		Instructions: s.instructions(),
		InitializedHandler: func(_ context.Context, req *mcp.InitializedRequest) {
			// With a resolver the label is set on each call's own manager;
			// with no manager (the moved server, see Moved) there is none.
			if s.Resolve != nil || s.M == nil {
				return
			}
			if p := req.Session.InitializeParams(); p != nil && p.ClientInfo != nil {
				s.M.SetAssistant(AssistantName(p.ClientInfo.Name))
			}
		},
	})
	s.register(srv)
	s.registerGuides(srv)
	if s.ReportImport != nil {
		s.registerReport(srv)
	}
	if s.Account != nil {
		s.registerAccount(srv)
	}
	if s.SavedGames != nil {
		s.registerSaved(srv)
	}
	srv.AddReceivingMiddleware(explicitLabels())
	return srv
}

// instructions is the server instructions' text before the guide list.
// Its opening paragraph stands alone within the first 512 bytes, because
// some clients (ChatGPT) are only guaranteed to read that much: what TCG
// Replay is, the iid rule and where the guides are. The rules follow.
const instructions = openingInstructions + `

- Locations: "active", "bench:N" (0-based), "hand", "deck", "deck:top", "deck:bottom", "discard", "lost", "prizes:N", "stadium". Prefix a seat to target the other side: "p1:active".
- In play mode you act as your own seat and only on your turn (promoting after a knockout is allowed any time). In review mode either seat may act at any time (pass seat; it defaults to the seat whose turn it is), though only the turn in progress can be ended.
- play_trainer, use_ability and attack open a compound action: following verbs join it until end_action, another opener, or end_turn. attach, bench, evolve and retreat join only if the card's text mentions doing so; otherwise they stand alone and close it. Effects on the opponent's side (the switch of Boss's Orders, Iono's draws) join it when you pass the opponent's seat.
- A Stadium whose card_text says it is played as a pair goes down with play_trainer naming both halves (iid and pair_iid); the playmat keeps the two as one Stadium.
- Every write returns the events and a delta, so you rarely need to re-read the board. Warnings are advisory, never blocking.
- Turns count both players: turn N is the first player's Nth turn and the second player's Nth turn. Logs show "T<N> <seat>"; always name the seat with a turn.
- Quote card text from card_text, not memory.
- After handing the player a turn (your end_turn in play mode, or a drill or line for them to play in review mode), call wait_for_turn and do what its result's next says, calling it again until the turn ends. Never ask the player to say "your turn" or "done"; on a check-in ask only "Still playing?".
- During the player's turn the playmat applies shuffle-hand-and-draw cards (Judge, Iono and the like) to your side itself; wait_for_turn stops only when your seat has a decision (a promotion or a card it cannot apply), and its next says what to do.`

// openingInstructions is the instructions' opening paragraph, which must
// fit in 512 bytes and make sense on its own (see TestInstructionsOpening).
const openingInstructions = `TCG Replay is a virtual Pokémon TCG playmat for importing, reviewing, replaying and playing games with the player. It is a playmat, not a rules engine: you police legality, and the server only checks that cards are where you say they are. Refer to every card by its instance ID (iid, such as "p2-12"), never by name; get_state lists the iids. Coaching workflows have guides: read the matching guide with the guide tool before you start one, or call guide with no name to list them.`

// boardInstruction is added to the instructions when results carry a board link.
const boardInstruction = "\n- Results of import_log, new_game and set_opponent_deck carry a board link: give it to the player so they can watch and act on the live board."

// instructions returns the server instructions: the playmat basics, the
// guide list, and the board-link line in hosted mode.
func (s *Server) instructions() string {
	ins := instructions + guideInstructions()
	if s.BoardURL == "" {
		return ins
	}
	return ins + boardInstruction
}

// withBoard adds this call's board link to a game-opening result in
// hosted mode.
func (s *Server) withBoard(ctx context.Context, res map[string]any) map[string]any {
	if b := s.board(ctx); b != "" {
		res["board"] = b
	}
	return res
}

// callKey is the context key for the game a tool call acts on.
type callKey struct{}

// boundCall is the game manager and board link one tool call acts on.
type boundCall struct {
	m     *game.Manager
	board string
	extra *mcp.RequestExtra
}

// bind finds the game manager and board link a tool call acts on (the
// caller's own when a resolver is set, else the server's single ones) and
// returns ctx carrying them.
func (s *Server) bind(ctx context.Context, req *mcp.CallToolRequest) (context.Context, error) {
	return s.bindWith(ctx, req, s.Resolve)
}

// bindWith is bind with the given resolver (nil for the server's single
// game manager).
func (s *Server) bindWith(ctx context.Context, req *mcp.CallToolRequest, resolve func(context.Context, *mcp.RequestExtra) (*game.Manager, string, error)) (context.Context, error) {
	var extra *mcp.RequestExtra
	if req != nil {
		extra = req.Extra
	}
	c := boundCall{m: s.M, board: s.BoardURL, extra: extra}
	if resolve != nil {
		m, board, err := resolve(ctx, extra)
		if err != nil {
			return ctx, err
		}
		c = boundCall{m: m, board: board, extra: extra}
		if req != nil && req.Session != nil {
			if p := req.Session.InitializeParams(); p != nil && p.ClientInfo != nil {
				m.SetAssistant(AssistantName(p.ClientInfo.Name))
			}
		}
	}
	return context.WithValue(ctx, callKey{}, c), nil
}

// m returns the game manager the tool call in ctx acts on.
func (s *Server) m(ctx context.Context) *game.Manager {
	if c, ok := ctx.Value(callKey{}).(boundCall); ok {
		return c.m
	}
	return s.M
}

// board returns the board link for the tool call in ctx ("" on the
// desktop).
func (s *Server) board(ctx context.Context) string {
	if c, ok := ctx.Value(callKey{}).(boundCall); ok {
		return c.board
	}
	return s.BoardURL
}

// AssistantName turns an MCP client's name ("claude-code",
// "codex-mcp-client", "gemini-cli-mcp-client", "openai-mcp") into a name for
// the playmat. ChatGPT connects as "openai-mcp"; Codex is checked first so
// its client keeps its own name.
func AssistantName(client string) string {
	c := strings.ToLower(client)
	for _, known := range []struct{ match, name string }{
		{"claude", "Claude"}, {"codex", "Codex"}, {"gemini", "Gemini"},
		{"chatgpt", "ChatGPT"}, {"openai", "ChatGPT"},
	} {
		if strings.Contains(c, known.match) {
			return known.name
		}
	}
	return client
}

// out renders v as indented JSON text.
func out(v any) (*mcp.CallToolResult, any, error) {
	if s, ok := v.(string); ok {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}, nil, nil
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(b)}}}, nil, nil
}

// add registers a tool on srv. Every tool that acts on a game goes through
// here, which binds each call to the game it acts on (see bind) before
// running h; a failure to find it comes back as a tool error, so the
// assistant can tell the user. Tools that need no game, such as guide, are
// registered beside it (see registerGuides).
func add[In any](s *Server, srv *mcp.Server, name, title, desc string, h func(context.Context, In) (any, error)) {
	addWith(s, srv, name, title, desc, s.Resolve, true, h)
}

// addQuiet is add for a tool whose calls are not activity on the game: it
// binds with ResolveQuiet when set, else Resolve, and is not one of the
// assistant's moves.
func addQuiet[In any](s *Server, srv *mcp.Server, name, title, desc string, h func(context.Context, In) (any, error)) {
	resolve := s.ResolveQuiet
	if resolve == nil {
		resolve = s.Resolve
	}
	addWith(s, srv, name, title, desc, resolve, false, h)
}

// addWith registers a tool, with its title and description, bound with
// resolve. When moves is set, each
// call counts as one of the assistant's moves, which keeps its acting
// lock from releasing itself.
func addWith[In any](s *Server, srv *mcp.Server, name, title, desc string, resolve func(context.Context, *mcp.RequestExtra) (*game.Manager, string, error), moves bool, h func(context.Context, In) (any, error)) {
	mcp.AddTool(srv, s.tool(name, title, desc), func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		ctx, err := s.bindWith(ctx, req, resolve)
		if err != nil {
			return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil, nil
		}
		if moves {
			s.m(ctx).AssistantMoved(false)
		}
		v, err := h(ctx, in)
		if err != nil {
			return nil, nil, err
		}
		return out(v)
	})
}

// SeatArg lets review mode choose the acting seat.
type SeatArg struct {
	Seat string `json:"seat,omitempty" jsonschema:"acting seat, review mode only; defaults to the seat whose turn it is"`
}

// EndTurnArg is end_turn's input.
type EndTurnArg struct {
	Seat  string `json:"seat,omitempty" jsonschema:"seat whose turn ends (review mode); default the turn in progress"`
	Force bool   `json:"force,omitempty" jsonschema:"end the turn even though an Active Spot is empty or prize cards are owed, when a card's effect allows it"`
}

// acting resolves the seat a verb acts for.
func (s *Server) acting(g *game.Game, override string) (state.Seat, error) {
	o := state.Seat(strings.ToLower(override))
	if o != "" && !o.Valid() {
		return "", fmt.Errorf("unknown seat %q", override)
	}
	if g.Mode() == game.ModePlay {
		if o != "" && o != s.ClaudeSeat {
			return "", fmt.Errorf("in play mode you act only as %s; set_mode review to act for %s", s.ClaudeSeat, o)
		}
		return s.ClaudeSeat, nil
	}
	if o != "" {
		return o, nil
	}
	st := g.State()
	if st.Phase != state.PhasePlaying {
		return "", errors.New("during setup in review mode, pass seat")
	}
	return st.Current, nil
}

// verb runs a write for the acting seat.
func (s *Server) verb(ctx context.Context, seatArg string, f func(g *game.Game, seat state.Seat) (*game.Result, error)) (any, error) {
	g, err := s.m(ctx).Current()
	if err != nil {
		return nil, err
	}
	seat, err := s.acting(g, seatArg)
	if err != nil {
		return nil, err
	}
	r, err := f(g, seat)
	if err != nil {
		return nil, err
	}
	if r, err = s.redact(g, r); err != nil {
		return nil, err
	}
	// A write on its own turn in play mode locks the board while the
	// assistant plays, even when no wait came first.
	if g.Mode() == game.ModePlay && g.State().Current == s.ClaudeSeat {
		s.m(ctx).AssistantMoved(true)
	}
	return r, nil
}

func parseLoc(spec string, def state.Seat) (state.Loc, error) {
	return state.ParseLoc(spec, def)
}

func iid(s string) state.IID { return state.IID(strings.TrimSpace(s)) }

// Inputs.

type (
	Empty   struct{}
	NewGame struct {
		DeckP1 string `json:"deck_p1" jsonschema:"p1 decklist in Pokémon TCG Live export format"`
		DeckP2 string `json:"deck_p2" jsonschema:"p2 decklist in Pokémon TCG Live export format"`
		NameP1 string `json:"name_p1,omitempty" jsonschema:"p1 player's display name on the board, e.g. Ash; optional"`
		NameP2 string `json:"name_p2,omitempty" jsonschema:"p2 player's display name on the board; optional"`
		ID     string `json:"id,omitempty" jsonschema:"game id; generated if empty"`
	}
	ImportLog struct {
		Log     string `json:"log" jsonschema:"the battle log text copied from Pokémon TCG Live, or a game record returned earlier by import_log, set_opponent_deck or get_record (pass it unchanged) to restore that exact game"`
		Deck    string `json:"deck,omitempty" jsonschema:"the log owner's decklist in TCG Live export format; required for a battle log; omit when log is a record"`
		OppDeck string `json:"opp_deck,omitempty" jsonschema:"optional assumed opponent decklist; fills cards the log never reveals, tagged as reference; omit when log is a record"`
		Me      string `json:"me,omitempty" jsonschema:"the log owner's player name; detected from the log if omitted; omit when log is a record"`
		ID      string `json:"id,omitempty" jsonschema:"game id; generated from the date and opponent if empty"`
	}
	Sample struct {
		Deck string `json:"deck,omitempty" jsonschema:"assumed list for the seat in TCG Live export format; it is reconciled with what the log proves and stored for later samples on any branch. Omit to reuse the last list given"`
		Seat string `json:"seat,omitempty" jsonschema:"whose hidden cards to sample; defaults to the player's opponent"`
		Seed uint64 `json:"seed,omitempty" jsonschema:"makes the sample reproducible; omit for a fresh one"`
	}
	OppDeck struct {
		Deck            string `json:"deck" jsonschema:"the assumed opponent list in TCG Live export format, 60 cards; set codes optional"`
		DiscardBranches bool   `json:"discard_branches,omitempty" jsonschema:"rebuild even though the game has branches, which are lost; only after the player agrees"`
	}
	Undo struct {
		N int `json:"n,omitempty" jsonschema:"moves to undo, default 1"`
	}
	ProfileArg struct {
		Seat string `json:"seat,omitempty" jsonschema:"whose list; defaults to the player's opponent"`
	}
	Mode struct {
		Mode string `json:"mode" jsonschema:"play or review"`
	}
	GetState struct {
		View string `json:"view,omitempty" jsonschema:"seat (your seat in play mode; any seat in review mode), coach (the player's seat: their hand plus the public board) or reveal (everything, review mode only). Default seat"`
		Seat string `json:"seat,omitempty" jsonschema:"for the seat view in review mode"`
	}
	GetLog struct {
		Since  int    `json:"since,omitempty" jsonschema:"only events after this id"`
		View   string `json:"view,omitempty" jsonschema:"seat, coach or reveal; default seat in play mode, reveal in review mode"`
		Branch string `json:"branch,omitempty" jsonschema:"read this branch instead of the current one, without moving the board (e.g. main while the player is on a practice branch)"`
	}
	WaitArg struct {
		Seat  string `json:"seat,omitempty" jsonschema:"review mode: the seat you handed to the player; defaults to the seat whose turn it is. Play mode: the player's seat only"`
		Since *int   `json:"since,omitempty" jsonschema:"omit to start waiting after a hand-over; pass the previous result's since to carry on"`
	}
	CardText struct {
		Card string `json:"card" jsonschema:"TCGdex card id (e.g. sv01-113) or a card iid (e.g. p2-12)"`
	}
	Draw struct {
		SeatArg
		N int `json:"n,omitempty" jsonschema:"cards to draw, default 1"`
	}
	IIDArg struct {
		SeatArg
		IID string `json:"iid" jsonschema:"iid of the Basic Pokémon in hand, e.g. p2-12"`
	}
	PlayTrainerArg struct {
		SeatArg
		IID  string `json:"iid" jsonschema:"iid of the Item, Supporter or Stadium in hand, e.g. p2-12"`
		Pair string `json:"pair_iid,omitempty" jsonschema:"For a Stadium played as a pair: the second, different print to play together with iid"`
	}
	BenchArg struct {
		SeatArg
		IID  string `json:"iid" jsonschema:"iid of the Pokémon in hand to bench, e.g. p2-12"`
		Slot *int   `json:"slot,omitempty" jsonschema:"bench slot, 0-based; first empty slot if omitted"`
	}
	StartGame struct {
		First string `json:"first" jsonschema:"seat that goes first: p1 or p2"`
	}
	Evolve struct {
		SeatArg
		IID    string `json:"iid" jsonschema:"evolution card in hand"`
		Target string `json:"target" jsonschema:"active or bench:N"`
	}
	Attach struct {
		SeatArg
		IID    string `json:"iid" jsonschema:"iid of the Energy or Tool in hand, e.g. p2-12"`
		Target string `json:"target" jsonschema:"active or bench:N"`
		As     string `json:"as,omitempty" jsonschema:"energy or tool; inferred from the card if omitted"`
	}
	Ability struct {
		SeatArg
		Slot string `json:"slot" jsonschema:"active or bench:N"`
		Name string `json:"name" jsonschema:"ability name"`
	}
	Retreat struct {
		SeatArg
		ToSlot int      `json:"to_slot" jsonschema:"bench slot of the new Active Pokémon"`
		Energy []string `json:"energy_iids,omitempty" jsonschema:"Energy iids to discard as the Retreat Cost"`
	}
	Switch struct {
		SeatArg
		ToSlot int `json:"to_slot" jsonschema:"bench slot of the new Active Pokémon"`
	}
	Attack struct {
		SeatArg
		Name   string `json:"name" jsonschema:"attack name as printed on the card"`
		Target string `json:"target,omitempty" jsonschema:"defaults to the opponent's active; a bare location means the opponent's side, prefix your seat for your own"`
		Damage int    `json:"damage" jsonschema:"damage to put on the target after Weakness and Resistance"`
	}
	TargetArg struct {
		SeatArg
		Target string `json:"target" jsonschema:"[seat:]active or [seat:]bench:N; your own side if no seat prefix"`
	}
	TakePrize struct {
		SeatArg
		Slot *int `json:"slot,omitempty" jsonschema:"prize slot 0-5; first remaining if omitted"`
	}
	Condition struct {
		SeatArg
		Target    string `json:"target" jsonschema:"[seat:]active or [seat:]bench:N, e.g. active or p1:bench:1; your own side if no seat prefix"`
		Condition string `json:"condition" jsonschema:"asleep, burned, confused, paralyzed, poisoned, or all (with clear)"`
		Clear     bool   `json:"clear,omitempty" jsonschema:"remove the condition instead of adding it"`
	}
	Damage struct {
		SeatArg
		Target string `json:"target" jsonschema:"[seat:]active or [seat:]bench:N, e.g. active or p1:bench:1; your own side if no seat prefix"`
		Amount int    `json:"amount" jsonschema:"damage to add (10 per counter); negative heals"`
	}
	Search struct {
		SeatArg
		Filter string `json:"filter,omitempty" jsonschema:"words matching name, category, stage, trainer type or Pokémon type, e.g. 'basic fighting'"`
		Whose  string `json:"whose,omitempty" jsonschema:"whose deck; default the acting seat"`
	}
	LookTop struct {
		SeatArg
		N     int    `json:"n" jsonschema:"how many cards to look at from the top"`
		Whose string `json:"whose,omitempty" jsonschema:"whose deck, p1 or p2; default the acting seat"`
	}
	Shuffle struct {
		SeatArg
		Whose string `json:"whose,omitempty" jsonschema:"whose deck to shuffle, p1 or p2; default the acting seat"`
	}
	Coin struct {
		SeatArg
		N int `json:"n,omitempty" jsonschema:"coins to flip, default 1"`
	}
	Move struct {
		SeatArg
		IID  string `json:"iid" jsonschema:"iid of the card to move, e.g. p2-12"`
		To   string `json:"to" jsonschema:"destination location; the card always stays on its owner's side"`
		Face string `json:"face,omitempty" jsonschema:"up or down"`
		As   string `json:"as,omitempty" jsonschema:"role in an occupied stack: pokemon, energy or tool"`
	}
	Reveal struct {
		SeatArg
		IIDs []string `json:"iids" jsonschema:"iids of the cards to reveal, e.g. p1-3"`
	}
	AddEffect struct {
		SeatArg
		Text      string `json:"text" jsonschema:"what the effect does, in words, e.g. Items locked"`
		On        string `json:"on,omitempty" jsonschema:"seat affected"`
		Source    string `json:"source,omitempty" jsonschema:"iid of the card causing it"`
		UntilTurn int    `json:"until_turn,omitempty" jsonschema:"expires at the end of this turn (turns count both players: turn 3 is each player's third turn); 0 means until removed"`
		UntilSeat string `json:"until_seat,omitempty" jsonschema:"seat whose turn the effect ends on (p1 or p2); required with until_turn"`
	}
	EffectID struct {
		SeatArg
		ID string `json:"id" jsonschema:"id of the lingering effect, as get_state lists it"`
	}
	Rewind struct {
		EventID int    `json:"event_id" jsonschema:"the new branch's head: state as it was right after this event"`
		Name    string `json:"name,omitempty" jsonschema:"branch name; generated if empty"`
		// DrawsLikeMain pins the branch's draws to the real game's.
		DrawsLikeMain bool `json:"draws_like_main,omitempty" jsonschema:"repeat main's draws on this branch: each draw takes the card main drew at the same point (same game turn, same order in the turn) while it is in the deck, even after a shuffle"`
	}
	Checkout struct {
		Branch        string `json:"branch" jsonschema:"name of an existing branch, e.g. main; list_branches lists them"`
		DrawsLikeMain *bool  `json:"draws_like_main,omitempty" jsonschema:"set whether this branch repeats main's draws; unchanged if omitted"`
	}
	Annotate struct {
		EventID   int    `json:"event_id" jsonschema:"id of the event the note belongs to, from get_log"`
		Text      string `json:"text" jsonschema:"the coaching note, shown on the timeline and as a toast; for a review finding, what happened in a sentence"`
		Category  string `json:"category,omitempty" jsonschema:"makes the note a review finding: one of perception, arithmetic, sequencing, fetch, resource, prize-trade, engine, dealt, none"`
		Verdict   string `json:"verdict,omitempty" jsonschema:"finding verdict: one of Strong play, Good, Reasonable, Worth examining, Mistake, Dealt"`
		Decision  string `json:"decision,omitempty" jsonschema:"finding: was the decision good or poor"`
		Outcome   string `json:"outcome,omitempty" jsonschema:"finding: did it turn out good or bad"`
		Better    string `json:"better,omitempty" jsonschema:"finding: the better line, if there was one"`
		Principle string `json:"principle,omitempty" jsonschema:"finding: one sentence for the player to remember"`
	}
)

func (s *Server) register(srv *mcp.Server) {
	add(s, srv, "ping", "Check the server is running", "Use this when you need to check the playmat server is alive, e.g. after a connection error. Do not use it to check on a game (get_state).", func(ctx context.Context, _ Empty) (any, error) {
		return "pong", nil
	})

	// Game management.
	add(s, srv, "new_game", "Start a new game", "Use this when the player wants to play a fresh game against you (read the play-game guide first). Do not use it for a game they already played; use import_log. Starts a new game from two TCG Live decklists. Loads, shuffles and draws opening hands, mulliganing any hand with no Basic Pokémon automatically: the warnings say how many times and how many extra cards the other player may draw (ask them, then draw). Then place actives (place_active, bench) and start_game, which refuses until both players have an Active Pokémon.", func(ctx context.Context, in NewGame) (any, error) {
		names := map[state.Seat]string{state.P1: in.NameP1, state.P2: in.NameP2}
		g, res, err := s.m(ctx).New(ctx, game.NewGameRequest{ID: in.ID, DeckP1: in.DeckP1, DeckP2: in.DeckP2, Names: names})
		if err != nil {
			return nil, err
		}
		if res, err = s.redact(g, res); err != nil {
			return nil, err
		}
		return s.withBoard(ctx, map[string]any{"game": g.ID, "result": compact(res)}), nil
	})
	add(s, srv, "import_log", "Import a TCG Live game", "Use this when the user pastes or attaches a Pokémon TCG Live battle log (Setup, \"<name>'s Turn\", \"<name> drew a card.\", \"<name> took a Prize card.\") or a saved game record, or asks to look at, review or analyse a game they played, even if they do not mention TCG Replay: import it here rather than reading the log yourself, and read the import-game guide first. Do not use it to start a fresh game (new_game). It needs the player's decklist (deck): if you do not have it, ask the player to paste the list they played (exported from the TCG Live deck editor) and import once they do; do not review the game from the log text instead. Imports a Pokémon TCG Live battle log as a new game in review mode, owner at p1 and opponent at p2. The owner's side is exact. Pass opp_deck, a likely 60-card list for the opponent's archetype, so both decks are complete: cards the log never names (prizes, hand, deck) are dealt at random from what the list has left. Without it they stay unknown; set_opponent_deck can add a list later. Returns the game summary, report.observed (the minimum count of each opponent card the log proves), problems and warnings. Also restores a game from its record: pass the record as log, alone. The result's record holds the log, both lists, the player's name and the seed: give it to the player to keep; importing it later rebuilds the identical game (branches and notes are not kept).", func(ctx context.Context, in ImportLog) (any, error) {
		res, err := s.m(ctx).Import(ctx, game.ImportRequest{ID: in.ID, Log: in.Log, Deck: in.Deck, OppDeck: in.OppDeck, Me: in.Me})
		if err != nil {
			return nil, s.importFailed(in, err)
		}
		g := res.Game
		warnings := res.Warnings
		return s.withBoard(ctx, map[string]any{"game": g.ID, "head": g.Head(), "mode": g.Mode(), "report": res.Report, "warnings": warnings, "record": res.Record}), nil
	})
	add(s, srv, "set_opponent_deck", "Set the opponent's likely deck", "Use this when an imported game's opponent cards show as unknown or the player wants another assumed opponent list. Do not use it to try one hand at a position (sample_hidden). Rebuilds the current imported game with an assumed opponent list: same log and seed, so the player's side is unchanged, and every opponent card the log never names is dealt at random from what the list has left. The list is reconciled with what the log proves (counts raised, missing cards added) and warnings say what changed. Replaces the game; refuses when it has branches unless discard_branches is set (ask the player first: the branches are lost). Returns the updated record.", func(ctx context.Context, in OppDeck) (any, error) {
		res, err := s.m(ctx).SetOpponentDeck(ctx, in.Deck, in.DiscardBranches)
		if err != nil {
			return nil, err
		}
		g := res.Game
		warnings := res.Warnings
		return s.withBoard(ctx, map[string]any{"game": g.ID, "head": g.Head(), "observed": res.Report.Observed, "problems": res.Report.Problems, "warnings": warnings, "record": res.Record}), nil
	})
	add(s, srv, "get_record", "Get the game record", "Use this when the player wants to keep an imported game to restore later. Do not use it to read the board (get_state) or moves (get_log). Returns the current game's record: the battle log, the player's name, both decklists and the seed, as JSON the player can keep in a note and later pass to import_log to restore the identical game. Games started with new_game have none.", func(ctx context.Context, _ Empty) (any, error) {
		rec, err := s.m(ctx).Record()
		if err != nil {
			return nil, err
		}
		return rec, nil
	})
	add(s, srv, "set_mode", "Switch play or review mode", "Use this when you need to switch between play mode (you act only as your seat; no reveal view) and review mode (act for either seat; reveal view allowed). Do not use it to move through the game (rewind, checkout).", func(ctx context.Context, in Mode) (any, error) {
		g, err := s.m(ctx).Current()
		if err != nil {
			return nil, err
		}
		if err := g.SetMode(game.Mode(in.Mode)); err != nil {
			return nil, err
		}
		return "mode " + in.Mode, nil
	})

	// Reading.
	add(s, srv, "get_state", "Read the board", "Use this when you need the current board through a view: zones, iids, damage, conditions, effects and the open action. Hidden cards show only their iid. Do not use it for earlier moves (get_log), or after every write: writes return a delta.", func(ctx context.Context, in GetState) (any, error) {
		g, err := s.m(ctx).Current()
		if err != nil {
			return nil, err
		}
		viewer, err := s.viewer(g, in.View, in.Seat)
		if err != nil {
			return nil, err
		}
		v, err := g.View(viewer, "get_state:"+viewName(in.View), string(actor))
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"game": g.ID, "branch": g.Branch(), "mode": g.Mode(), "open_action": g.OpenAction(),
			"board": v,
		}, nil
	})
	add(s, srv, "get_log", "Read the game log", "Use this when you need a branch's events as text lines, redacted for the view, e.g. what happened in a turn or event ids to rewind to or annotate. It reads the current branch, or the one named in branch without moving the board: never checkout a branch just to read it, since the player's board follows checkouts. Do not use it for the current position (get_state).", func(ctx context.Context, in GetLog) (any, error) {
		g, err := s.m(ctx).Current()
		if err != nil {
			return nil, err
		}
		view := in.View
		if view == "" && g.Mode() == game.ModeReview {
			view = "reveal"
		}
		viewer, err := s.viewer(g, view, "")
		if err != nil {
			return nil, err
		}
		lines, err := g.BranchLog(in.Branch, in.Since, viewer, "get_log:"+viewName(view), string(actor))
		if err != nil {
			return nil, err
		}
		var b strings.Builder
		for _, l := range lines {
			b.WriteString(l.String())
			b.WriteByte('\n')
		}
		if b.Len() == 0 {
			return "no events", nil
		}
		return b.String(), nil
	})
	add(s, srv, "get_warnings", "Check rule warnings", "Use this when you want the current turn's invariant violations and soft rule warnings, e.g. before end_turn. Do not use it as a rules engine: warnings are advisory and you police legality.", func(ctx context.Context, _ Empty) (any, error) {
		g, err := s.m(ctx).Current()
		if err != nil {
			return nil, err
		}
		w := g.Warnings()
		if len(w) == 0 {
			return "no warnings", nil
		}
		return w, nil
	})
	add(s, srv, "card_text", "Look up card text", "Use this when you need a card's text from the published card sets, by TCGdex id or iid. Quote this rather than memory. Do not use it to find where a card is (get_state).", func(ctx context.Context, in CardText) (any, error) {
		def := strings.TrimSpace(in.Card)
		if g, err := s.m(ctx).Current(); err == nil {
			if c, ok := g.State().Cards[state.IID(def)]; ok {
				if c.Def == "" {
					return nil, fmt.Errorf("%s is hidden or unresolved (%s)", def, c.Name)
				}
				def = c.Def
			}
		}
		// The open game's own snapshot, so its card text never changes
		// under it; the current catalogue with no game open.
		db := s.m(ctx).CardDB()
		if db == nil {
			return nil, errors.New("no card database")
		}
		c, err := db.Card(ctx, def)
		if err != nil {
			return nil, err
		}
		return c.Text(), nil
	})

	// Setup verbs.
	add(s, srv, "mulligan", "Mulligan a hand", "Use this when a seat must shuffle its hand into its deck and draw a new hand of 7 during setup (new_game already mulligans hands with no Basic Pokémon). Do not use it after the game starts; use move, shuffle and draw.", func(ctx context.Context, in SeatArg) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) { return g.Mulligan(seat, actor) })
	})
	add(s, srv, "place_active", "Place the starting Active Pokémon", "Use this when setting up, to put a Basic Pokémon from hand into your empty Active Spot. Do not use it to promote after a knockout (switch) or to bench (bench).", func(ctx context.Context, in IIDArg) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			return g.PlaceActive(seat, actor, iid(in.IID))
		})
	})
	add(s, srv, "start_game", "Start the first turn", "Use this when setup is done: deal prizes to both seats and start turn 1; the first player draws. Do not use it to open a game (new_game comes first).", func(ctx context.Context, in StartGame) (any, error) {
		g, err := s.m(ctx).Current()
		if err != nil {
			return nil, err
		}
		return g.StartGame(state.Seat(strings.ToLower(in.First)), actor)
	})

	// Turn verbs.
	add(s, srv, "draw", "Draw cards", "Use this when a card makes a seat draw n cards (default 1). Do not use it for the turn's opening draw (start_game and end_turn make it), prizes (take_prize) or a chosen deck card (search_deck, then move).", func(ctx context.Context, in Draw) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) { return g.Draw(seat, actor, max(in.N, 1)) })
	})
	add(s, srv, "bench", "Bench a Pokémon", "Use this when a seat puts a Pokémon from hand onto the bench. Do not use it to evolve (evolve), for the starting Active (place_active), or for a card not in hand (move).", func(ctx context.Context, in BenchArg) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			slot := -1
			if in.Slot != nil {
				slot = *in.Slot
			}
			return g.Bench(seat, actor, iid(in.IID), slot)
		})
	})
	add(s, srv, "evolve", "Evolve a Pokémon", "Use this when a seat evolves a Pokémon in play with a card from hand. Clears Special Conditions. Do not use it to put a Basic into play (bench, place_active).", func(ctx context.Context, in Evolve) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			l, err := parseLoc(in.Target, seat)
			if err != nil {
				return nil, err
			}
			return g.Evolve(seat, actor, iid(in.IID), l)
		})
	})
	add(s, srv, "attach", "Attach Energy or a Tool", "Use this when a seat attaches an Energy or Tool from hand to one of its own Pokémon. Do not use it for a card from the discard pile or deck, or onto the opponent's Pokémon; use move with as.", func(ctx context.Context, in Attach) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			l, err := parseLoc(in.Target, seat)
			if err != nil {
				return nil, err
			}
			return g.Attach(seat, actor, iid(in.IID), l, in.As)
		})
	})
	add(s, srv, "play_trainer", "Play a Trainer card", "Use this when a seat plays an Item, Supporter or Stadium from hand (Tools use attach). Opens a compound action; follow with the verbs that resolve it, then end_action. For a Stadium played as a pair (its card text says so), pass the second print as pair_iid; playing one half onto a lone half completes the pair. Do not use it for an Ability (use_ability).", func(ctx context.Context, in PlayTrainerArg) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			return g.PlayTrainerWith(seat, actor, iid(in.IID), iid(in.Pair))
		})
	})
	add(s, srv, "use_ability", "Use an Ability", "Use this when a seat declares an Ability. Opens a compound action; follow with the verbs that resolve it, then end_action. Do not use it for attacks (attack).", func(ctx context.Context, in Ability) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			l, err := parseLoc(in.Slot, seat)
			if err != nil {
				return nil, err
			}
			return g.UseAbility(seat, actor, l, in.Name)
		})
	})
	add(s, srv, "retreat", "Retreat the Active Pokémon", "Use this when a seat retreats: discard Energy for the Retreat Cost and switch the Active Pokémon with a benched one. Clears Special Conditions. Do not use it for a free switch or a promotion; use switch.", func(ctx context.Context, in Retreat) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			es := make([]state.IID, len(in.Energy))
			for i, e := range in.Energy {
				es[i] = iid(e)
			}
			return g.Retreat(seat, actor, in.ToSlot, es)
		})
	})
	add(s, srv, "switch", "Switch the Active Pokémon", "Use this when a card switches the Active Pokémon with a benched one without paying a cost (e.g. Switch, Boss's Orders on yourself), or to promote into an empty Active Spot after a knockout. Do not use it for a retreat that pays the Retreat Cost (retreat).", func(ctx context.Context, in Switch) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) { return g.Switch(seat, actor, in.ToSlot) })
	})
	add(s, srv, "attack", "Declare an attack", "Use this when a seat declares an attack and puts damage on the target. Opens a compound action for side effects; then knock_out, take_prize and end_turn as needed. Do not use it for damage counters from an effect or Checkup (place_damage).", func(ctx context.Context, in Attack) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			target := in.Target
			if target == "" {
				target = "active"
			}
			l, err := parseLoc(target, seat.Other())
			if err != nil {
				return nil, err
			}
			return g.Attack(seat, actor, in.Name, l, in.Damage)
		})
	})
	add(s, srv, "knock_out", "Knock Out a Pokémon", "Use this when a Pokémon is Knocked Out: moves every card of it to its owner's discard pile; then take_prize and switch. Do not use it to discard one card (move).", func(ctx context.Context, in TargetArg) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			l, err := parseLoc(in.Target, seat)
			if err != nil {
				return nil, err
			}
			return g.KnockOut(seat, actor, l)
		})
	})
	add(s, srv, "take_prize", "Take a prize card", "Use this when a seat takes one of its prize cards into hand, one call per prize. Do not use it to draw (draw).", func(ctx context.Context, in TakePrize) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			slot := -1
			if in.Slot != nil {
				slot = *in.Slot
			}
			return g.TakePrize(seat, actor, slot)
		})
	})
	add(s, srv, "set_condition", "Set a Special Condition", "Use this when a Pokémon gains or loses a Special Condition (add or clear). Do not use it for Poison or Burn damage (place_damage) or after evolve or retreat, which clear conditions.", func(ctx context.Context, in Condition) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			l, err := parseLoc(in.Target, seat)
			if err != nil {
				return nil, err
			}
			return g.SetCondition(seat, actor, l, strings.ToLower(in.Condition), !in.Clear)
		})
	})
	add(s, srv, "place_damage", "Place damage counters", "Use this when an effect or Pokémon Checkup adds damage to a Pokémon (negative heals). Heal or place any amount in one call: to heal all of it, pass minus its current damage, never one call per 10. Do not use it for an attack's damage to its target (attack).", func(ctx context.Context, in Damage) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			l, err := parseLoc(in.Target, seat)
			if err != nil {
				return nil, err
			}
			return g.PlaceDamage(seat, actor, l, in.Amount)
		})
	})
	add(s, srv, "end_turn", "End the turn", "Use this when the acting seat ends its turn. The opponent's turn starts and they draw a card. Refused while a player with a Benched Pokémon has an empty Active Spot (promote first) or while prize cards are owed for this turn's Knock Outs (take them first); force overrides both when an effect changes the rules. The exception is the opponent's empty Active Spot: your turn ends with a warning and they promote at the start of theirs, on the board or (in review mode) with switch. Do not use it to close a compound action (end_action). In play mode, call wait_for_turn next.", func(ctx context.Context, in EndTurnArg) (any, error) {
		r, err := s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			return g.EndTurnWith(seat, actor, game.EndTurnOptions{Force: in.Force})
		})
		if err == nil {
			s.m(ctx).AssistantDone()
		}
		return r, err
	})
	add(s, srv, "end_action", "Close the open action", "Use this when the verbs resolving play_trainer, use_ability or attack are done: closes the open compound action. Do not use it to end the turn (end_turn).", func(ctx context.Context, _ Empty) (any, error) {
		g, err := s.m(ctx).Current()
		if err != nil {
			return nil, err
		}
		if id, warn := g.EndActionChecked(); id != "" {
			if len(warn) > 0 {
				return map[string]any{"closed": id, "warnings": warn}, nil
			}
			return "closed " + id, nil
		}
		return "no open action", nil
	})
	addQuiet(s, srv, "wait_for_turn", "Wait for the player's turn", "Use this when you have handed the player a turn (end_turn in play mode; a drill, a practice turn or a line for them to play in review mode): call this in the same reply and act on the result. Never end your reply to wait for the player: until you call this, nothing sees their moves. Each call returns within about 15 seconds; outcome still_waiting means the player is still playing, so call it again. Cards like Judge or Iono happen on your side by themselves and are listed in applied; outcome decide means your seat must act now (promote or answer a card), then call this again. Do not use it before handing over a turn.", s.waitForTurn)

	// Deck and randomness.
	add(s, srv, "search_deck", "Search a deck", "Use this when a card lets a seat search a deck: lists its cards sorted by category and name (never in true order). Then move or bench what you take, and shuffle. Do not use it to see the top cards in order (look_top).", func(ctx context.Context, in Search) (any, error) {
		g, err := s.m(ctx).Current()
		if err != nil {
			return nil, err
		}
		seat, err := s.acting(g, in.Seat)
		if err != nil {
			return nil, err
		}
		whose := seat
		if in.Whose != "" {
			whose = state.Seat(strings.ToLower(in.Whose))
		}
		return g.SearchDeck(whose, in.Filter, "search_deck", string(actor))
	})
	add(s, srv, "look_top", "Look at the top of a deck", "Use this when a card lets a seat look at the top n cards of a deck, top first. Do not use it to search the whole deck (search_deck).", func(ctx context.Context, in LookTop) (any, error) {
		g, err := s.m(ctx).Current()
		if err != nil {
			return nil, err
		}
		seat, err := s.acting(g, in.Seat)
		if err != nil {
			return nil, err
		}
		whose := seat
		if in.Whose != "" {
			whose = state.Seat(strings.ToLower(in.Whose))
		}
		return g.LookTop(whose, in.N, "look_top", string(actor))
	})
	add(s, srv, "shuffle", "Shuffle a deck", "Use this when a card or search ends with shuffling a deck (yours by default). Do not use it to shuffle a hand in; move the cards to the deck first.", func(ctx context.Context, in Shuffle) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			whose := seat
			if in.Whose != "" {
				whose = state.Seat(strings.ToLower(in.Whose))
			}
			return g.Shuffle(seat, actor, whose)
		})
	})
	add(s, srv, "coin_flip", "Flip coins", "Use this when a card calls for coin flips: flips n coins (default 1); results are recorded. Do not use it to replay a flip from an imported log; act on the logged result.", func(ctx context.Context, in Coin) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) { return g.CoinFlip(seat, actor, in.N) })
	})

	// Escape hatches.
	add(s, srv, "move", "Move a card", "Use this when no specific verb fits: an escape hatch to move any card to any location on its owner's side (deck to hand, discard to deck, Lost Zone, Energy from discard onto a Pokémon). Do not use it when draw, bench, attach, evolve, retreat, switch, play_trainer, knock_out or take_prize fits; they record the play properly.", func(ctx context.Context, in Move) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			l, err := parseLoc(in.To, seat)
			if err != nil {
				return nil, err
			}
			return g.Move(seat, actor, iid(in.IID), l, in.Face, in.As)
		})
	})
	add(s, srv, "reveal", "Reveal cards", "Use this when a card makes a seat reveal cards to both players. Do not use it to look privately (look_top, search_deck).", func(ctx context.Context, in Reveal) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			ids := make([]state.IID, len(in.IIDs))
			for i, x := range in.IIDs {
				ids[i] = iid(x)
			}
			return g.Reveal(seat, actor, ids)
		})
	})
	add(s, srv, "add_effect", "Record a lingering effect", "Use this when a card leaves a lingering effect to record, e.g. 'Items locked' on p1 until the end of p1's turn 3 (until_turn 3, until_seat p1). Do not use it for Special Conditions (set_condition) or damage (place_damage).", func(ctx context.Context, in AddEffect) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) {
			on := seat.Other()
			if in.On != "" {
				on = state.Seat(strings.ToLower(in.On))
			}
			return g.AddEffect(seat, actor, in.Text, on, iid(in.Source), in.UntilTurn, state.Seat(strings.ToLower(in.UntilSeat)))
		})
	})
	add(s, srv, "remove_effect", "Remove a lingering effect", "Use this when a lingering effect ends early or was a mistake: removes it (get_state lists effect ids). Do not use it for one with until_turn, which expires by itself.", func(ctx context.Context, in EffectID) (any, error) {
		return s.verb(ctx, in.Seat, func(g *game.Game, seat state.Seat) (*game.Result, error) { return g.RemoveEffect(seat, actor, in.ID) })
	})

	// Branches.
	add(s, srv, "list_branches", "List branches", "Use this when you need the game's branches with their head events (main is the real game). Do not use it to read a branch's moves (get_log).", func(ctx context.Context, _ Empty) (any, error) {
		g, err := s.m(ctx).Current()
		if err != nil {
			return nil, err
		}
		return g.Branches(), nil
	})
	add(s, srv, "rewind", "Rewind to an earlier point", "Use this when you want the board at an earlier event, to replay a turn or test a line. Creates a new branch whose head is event_id and checks it out. Nothing is deleted; the old branch keeps its head. Pass draws_like_main to replay the real game's draws on the branch. Do not use it to take back your last moves (undo) or to return to an existing branch (checkout).", func(ctx context.Context, in Rewind) (any, error) {
		g, err := s.m(ctx).Current()
		if err != nil {
			return nil, err
		}
		name, err := g.Rewind(in.EventID, in.Name)
		if err != nil {
			return nil, err
		}
		if in.DrawsLikeMain {
			if err := g.SetDrawsLikeMain(true); err != nil {
				return nil, err
			}
			return fmt.Sprintf("on branch %s at event %d; draws repeat main's", name, in.EventID) + handOffHint(g), nil
		}
		return fmt.Sprintf("on branch %s at event %d", name, in.EventID) + handOffHint(g), nil
	})
	add(s, srv, "undo", "Undo moves", "Use this when you want to take back moves made on the playmat: steps the current branch back over its last n moves (default 1); its head moves to just before them. The events stay in the log. Only moves made on the playmat can be undone, never the imported game itself. Do not use it to go back in an imported game (rewind).", func(ctx context.Context, in Undo) (any, error) {
		g, err := s.m(ctx).Current()
		if err != nil {
			return nil, err
		}
		head, err := g.Undo(in.N)
		if err != nil {
			return nil, err
		}
		return fmt.Sprintf("branch %s now at event %d", g.Branch(), head), nil
	})
	add(s, srv, "checkout", "Switch to a branch", "Use this when you want to switch to an existing branch, such as main after trying a line. Do not use it to make a new branch (rewind) or to swap Pokémon (switch).", func(ctx context.Context, in Checkout) (any, error) {
		g, err := s.m(ctx).Current()
		if err != nil {
			return nil, err
		}
		if err := g.Checkout(in.Branch); err != nil {
			return nil, err
		}
		if in.DrawsLikeMain != nil {
			if err := g.SetDrawsLikeMain(*in.DrawsLikeMain); err != nil {
				return nil, err
			}
		}
		return fmt.Sprintf("on branch %s at event %d", in.Branch, g.Head()) + handOffHint(g), nil
	})

	// Opponent inference.
	add(s, srv, "get_profile", "Read what is known of a deck", "Use this when you build or check an assumed list for a seat, e.g. to propose a list for sample_hidden. Returns what is known and assumed: the stored assumed list (with the minimum counts the whole log proves) and seen_so_far, the most copies of each card the player had seen at once by the current head. Do not use it to change cards (sample_hidden, set_opponent_deck).", func(ctx context.Context, in ProfileArg) (any, error) {
		g, err := s.m(ctx).Current()
		if err != nil {
			return nil, err
		}
		seat, err := s.otherSeat(in.Seat)
		if err != nil {
			return nil, err
		}
		return g.Profile(seat)
	})
	add(s, srv, "sample_hidden", "Sample the opponent's hidden cards", "Use this when you want to test a line against what the opponent might hold: gives their hidden cards (hand, deck order, prizes) plausible identities at the head of the current branch. Cards the player can see keep their identities, and cards they saw that are now hidden stay out of the prizes. Rewind first, then sample; to try several hands, rewind to the same event again for each. Review mode only. Returns the sampled hand and prizes. Do not use it to set the game's opponent list (set_opponent_deck).", func(ctx context.Context, in Sample) (any, error) {
		g, err := s.m(ctx).Current()
		if err != nil {
			return nil, err
		}
		seat, err := s.otherSeat(in.Seat)
		if err != nil {
			return nil, err
		}
		list, warnings, err := s.m(ctx).ParseDeck(ctx, in.Deck, "deck")
		if err != nil {
			return nil, err
		}
		res, err := g.SampleHidden(seat, actor, list, in.Seed)
		if err != nil {
			return nil, err
		}
		res.Warnings = append(warnings, res.Warnings...)
		return res, nil
	})

	// Coaching.
	add(s, srv, "annotate", "Add a coaching note", "Use this when you want to attach a coaching note to an event; it shows on the timeline and as a toast. For a review finding, also give category, verdict, decision, outcome, better and principle: the playmat checks them and writes the note as \"Finding (...)\". Do not use it for card effects (add_effect).", func(ctx context.Context, in Annotate) (any, error) {
		g, err := s.m(ctx).Current()
		if err != nil {
			return nil, err
		}
		f := in.finding()
		if err := g.Annotate(in.EventID, string(actor), in.Text, f); err != nil {
			return nil, err
		}
		if f == nil || s.SavedGames == nil {
			return "noted", nil
		}
		// A finding saves the game, so a review is never lost; a failed
		// save never fails the note.
		e, err := s.save(ctx, g, nil)
		if err != nil {
			return "noted; the game could not be saved: " + err.Error(), nil
		}
		return "noted; game saved as " + e.ID, nil
	})
}

// finding returns the note's review finding, or nil for a plain note: any
// finding field makes it one, so a finding missing its category is refused
// rather than quietly saved as a plain note.
func (in Annotate) finding() *store.Finding {
	if in.Category == "" && in.Verdict == "" && in.Decision == "" && in.Outcome == "" && in.Better == "" && in.Principle == "" {
		return nil
	}
	return &store.Finding{Category: in.Category, Verdict: in.Verdict, Decision: in.Decision, Outcome: in.Outcome, Better: in.Better, Principle: in.Principle}
}

// handOffHint is added to a review-mode branch move that leaves a turn in
// progress: assistants that ask the player to play it tend to end their
// reply there, and then nothing sees the player's moves.
func handOffHint(g *game.Game) string {
	seat := g.State().Current
	if g.Mode() != game.ModeReview || seat == "" {
		return ""
	}
	return fmt.Sprintf(". It is %s's turn. If you hand this turn to the player to play on the board, ask for their play and call wait_for_turn with seat %s in this same reply, then keep calling it as its next says; do not end your reply to wait for them.", seat, seat)
}

// otherSeat parses a seat argument, defaulting to the seat opposite the player.
func (s *Server) otherSeat(arg string) (state.Seat, error) {
	if arg == "" {
		return s.HumanSeat.Other(), nil
	}
	seat := state.Seat(strings.ToLower(arg))
	if !seat.Valid() {
		return "", fmt.Errorf("unknown seat %q", arg)
	}
	return seat, nil
}

func viewName(v string) string {
	if v == "" {
		return "seat"
	}
	return v
}

// viewer maps a view name to the seat whose view it is ("" for reveal).
func (s *Server) viewer(g *game.Game, view, seatArg string) (state.Seat, error) {
	switch strings.ToLower(view) {
	case "", "seat":
		if g.Mode() == game.ModeReview && seatArg != "" {
			seat := state.Seat(strings.ToLower(seatArg))
			if !seat.Valid() {
				return "", fmt.Errorf("unknown seat %q", seatArg)
			}
			return seat, nil
		}
		if seatArg != "" && state.Seat(strings.ToLower(seatArg)) != s.ClaudeSeat {
			return "", fmt.Errorf("in play mode the seat view is %s's; use view coach for %s", s.ClaudeSeat, s.HumanSeat)
		}
		return s.ClaudeSeat, nil
	case "coach":
		return s.HumanSeat, nil
	case "reveal":
		if g.Mode() != game.ModeReview {
			return "", errors.New("the reveal view is only available in review mode")
		}
		return "", nil
	}
	return "", fmt.Errorf("unknown view %q", view)
}

// redact rewrites a write's delta for Claude's seat in play mode, so a
// result never names a card that seat cannot see (the player's opening
// hand, their draws). Review mode shows everything, as get_log does.
func (s *Server) redact(g *game.Game, r *game.Result) (*game.Result, error) {
	if r == nil || g.Mode() != game.ModePlay {
		return r, nil
	}
	delta, err := g.DeltaFor(r, s.ClaudeSeat)
	if err != nil {
		return nil, err
	}
	c := *r
	c.Delta = delta
	return &c, nil
}

// compact trims a result for setup, whose delta lists 100+ events.
func compact(r *game.Result) any {
	if len(r.Delta) <= 30 {
		return r
	}
	return map[string]any{
		"action_id": r.ActionID,
		"events":    fmt.Sprintf("%d..%d", r.Events[0], r.Events[len(r.Events)-1]),
		"delta":     fmt.Sprintf("%d events (use get_state to see the board)", len(r.Delta)),
		"warnings":  r.Warnings,
	}
}
