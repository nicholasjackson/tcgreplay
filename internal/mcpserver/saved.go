package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nicholasjackson/tcgreplay/internal/game"
	"github.com/nicholasjackson/tcgreplay/internal/savedgames"
	"github.com/nicholasjackson/tcgreplay/internal/state"
)

// SaveGame is save_game's input.
type SaveGame struct {
	MyDeck  string `json:"my_deck,omitempty" jsonschema:"a short name for the player's deck, such as Mega Lucario ex; kept for later saves"`
	OppDeck string `json:"opp_deck,omitempty" jsonschema:"a short name for the opponent's deck archetype, such as Dragapult ex; kept for later saves"`
}

// SavedID is the input of the tools that act on one saved game.
type SavedID struct {
	ID string `json:"id" jsonschema:"the saved game's id, from saved_games"`
}

// DeleteSaved is delete_saved_game's input.
type DeleteSaved struct {
	ID  string `json:"id,omitempty" jsonschema:"the saved game to delete, from saved_games"`
	All bool   `json:"all,omitempty" jsonschema:"delete every saved game instead (ask the player first)"`
}

// History is get_history's input.
type History struct {
	Category string `json:"category,omitempty" jsonschema:"only findings in this category: perception, arithmetic, sequencing, fetch, resource, prize-trade, engine, dealt or none"`
	Verdict  string `json:"verdict,omitempty" jsonschema:"only findings with this verdict: Strong play, Good, Reasonable, Worth examining, Mistake or Dealt"`
	Matchup  string `json:"matchup,omitempty" jsonschema:"only findings from games whose matchup contains this, such as a deck name"`
	Limit    int    `json:"limit,omitempty" jsonschema:"most findings to return; default 50"`
}

// errNoSaved is the answer for an id the player has no saved game under.
var errNoSaved = errors.New("no saved game has that id; saved_games lists them")

// player returns the saved games of the player the call in ctx acts for.
func (s *Server) player(ctx context.Context) (savedgames.Player, error) {
	var extra *mcp.RequestExtra
	if c, ok := ctx.Value(callKey{}).(boundCall); ok {
		extra = c.extra
	}
	return s.SavedGames(ctx, extra)
}

// owner is the player's seat in g: p1 in an imported game, otherwise the
// human seat.
func (s *Server) owner(g *game.Game) state.Seat {
	if _, imported := g.Record(); imported {
		return state.P1
	}
	return s.HumanSeat
}

// save saves g for the player the call in ctx acts for, with deck labels
// (by seat) when given.
func (s *Server) save(ctx context.Context, g *game.Game, labels map[state.Seat]string) (savedgames.Entry, error) {
	p, err := s.player(ctx)
	if err != nil {
		return savedgames.Entry{}, err
	}
	sg, err := g.Saved(s.owner(g), labels)
	if err != nil {
		return savedgames.Entry{}, err
	}
	return p.Save(ctx, sg)
}

// savedLine is one saved game as saved_games lists it.
type savedLine struct {
	ID       string    `json:"id"`
	Saved    time.Time `json:"saved"`
	MyDeck   string    `json:"my_deck,omitempty"`
	OppDeck  string    `json:"opp_deck,omitempty"`
	Result   string    `json:"result"` // won, lost or unfinished
	Findings int       `json:"findings"`
}

func lineOf(e savedgames.Entry) savedLine {
	l := savedLine{ID: e.ID, Saved: e.Saved, MyDeck: e.Labels[e.Owner], OppDeck: e.Labels[e.Owner.Other()], Findings: e.Findings, Result: "unfinished"}
	switch e.Result {
	case "":
	case e.Owner:
		l.Result = "won"
	default:
		l.Result = "lost"
	}
	return l
}

// savedList is saved_games' result: it opens with the count and how to
// delete, as the player is told.
type savedList struct {
	Summary string      `json:"summary"`
	Games   []savedLine `json:"games"`
}

func countText(n int) string {
	if n == 1 {
		return "1 saved game"
	}
	return fmt.Sprintf("%d saved games", n)
}

const deleteHint = "To delete one, call delete_saved_game with its id; to delete them all, call it with all set to true (ask the player first)."

// registerSaved adds the saved-game tools, offered only when s.SavedGames
// is set.
func (s *Server) registerSaved(srv *mcp.Server) {
	add(s, srv, "save_game", "Save the game", "Use this when the player asks to keep the current game (imported or played) to come back to in a later chat. A game is also saved by itself whenever annotate records a review finding, so you rarely need it during a review. Do not use it to share a game with someone else (get_record). Saves the whole game, both hands, every practice branch and note, privately for this player; saving again updates the same saved game. Optionally name each deck (my_deck, opp_deck) so the list shows the matchup.", func(ctx context.Context, in SaveGame) (any, error) {
		g, err := s.m(ctx).Current()
		if err != nil {
			return nil, err
		}
		me := s.owner(g)
		labels := map[state.Seat]string{me: in.MyDeck, me.Other(): in.OppDeck}
		e, err := s.save(ctx, g, labels)
		if err != nil {
			return nil, err
		}
		return map[string]any{"saved": e.ID, "game": lineOf(e), "next": "Tell the player in one line that the game is saved and can be reopened in a later chat."}, nil
	})
	add(s, srv, "saved_games", "List saved games", "Use this when the player asks what games they have saved, or to find one to reopen or delete. Do not use it for findings across games. Lists the player's saved games, newest first: each with its id, when it was saved, the decks, the result and how many findings it has. The summary gives the count and how to delete games: pass it on.", func(ctx context.Context, _ Empty) (any, error) {
		p, err := s.player(ctx)
		if err != nil {
			return nil, err
		}
		es, err := p.List(ctx)
		if err != nil {
			return nil, err
		}
		res := savedList{Summary: countText(len(es)) + ". " + deleteHint, Games: []savedLine{}}
		if len(es) == 0 {
			res.Summary = "No saved games yet. A game is saved when a review records a finding, or with save_game."
		}
		for _, e := range es {
			res.Games = append(res.Games, lineOf(e))
		}
		return res, nil
	})
	add(s, srv, "open_saved_game", "Open a saved game", "Use this when the player wants to go back to a game they saved, by its id from saved_games. Do not use it to import a battle log (import_log). Replaces the current game on the board with the saved one, exactly as it was: every practice branch, note and finding, with hidden cards still hidden. Give the player the board link.", func(ctx context.Context, in SavedID) (any, error) {
		p, err := s.player(ctx)
		if err != nil {
			return nil, err
		}
		sg, err := p.Get(ctx, strings.TrimSpace(in.ID))
		if errors.Is(err, savedgames.ErrNotFound) {
			return nil, errNoSaved
		}
		if err != nil {
			return nil, err
		}
		g, err := s.m(ctx).Open(sg)
		if err != nil {
			return nil, err
		}
		var branches []string
		for _, b := range g.Branches() {
			branches = append(branches, b.Name)
		}
		return s.withBoard(ctx, map[string]any{"game": g.ID, "saved": sg.ID, "head": g.Head(), "branch": g.Branch(), "branches": branches, "mode": g.Mode(), "findings": sg.Findings}), nil
	})
	add(s, srv, "get_history", "Read findings across saved games", "Use this when you need the player's past review findings across their saved games: to pick replay-drill positions, to look for a recurring mistake, or when the player asks what they keep getting wrong. Do not use it for the open game's notes (get_log). Returns the structured findings, newest first, each with its saved game's id, the event, turn and seat, the matchup, and the finding's category, verdict, decision, outcome, what happened, better line and principle; filter by category, verdict or matchup. Open a finding's game with open_saved_game, then rewind to its event.", func(ctx context.Context, in History) (any, error) {
		p, err := s.player(ctx)
		if err != nil {
			return nil, err
		}
		refs, err := p.History(ctx, savedgames.Filter{Category: in.Category, Verdict: in.Verdict, Matchup: in.Matchup, Limit: in.Limit})
		if err != nil {
			return nil, err
		}
		if len(refs) == 0 {
			return "No findings match. Findings are recorded in saved games when a review records them with annotate.", nil
		}
		return map[string]any{"count": len(refs), "findings": refs}, nil
	})
	add(s, srv, "delete_saved_game", "Delete saved games", "Use this when the player asks to delete a saved game (id) or all of them (all). Do not use it to clear the board. Deletion cannot be undone: confirm with the player first.", func(ctx context.Context, in DeleteSaved) (any, error) {
		p, err := s.player(ctx)
		if err != nil {
			return nil, err
		}
		id := strings.TrimSpace(in.ID)
		switch {
		case in.All && id != "":
			return nil, errors.New("pass either id or all, not both")
		case in.All:
			n, err := p.DeleteAll(ctx)
			if err != nil {
				return nil, err
			}
			return fmt.Sprintf("Deleted %s.", countText(n)), nil
		case id == "":
			return nil, errors.New("pass the id of the saved game to delete, from saved_games, or all set to true")
		}
		if err := p.Delete(ctx, id); errors.Is(err, savedgames.ErrNotFound) {
			return nil, errNoSaved
		} else if err != nil {
			return nil, err
		}
		return "Deleted saved game " + id + ".", nil
	})
}
