package usergames

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nicholasjackson/tcgreplay/internal/game"
	"github.com/nicholasjackson/tcgreplay/internal/hostauth"
	"github.com/nicholasjackson/tcgreplay/internal/savedgames"
	"github.com/nicholasjackson/tcgreplay/internal/telemetry"
)

// SavedGames is the MCP tool server's SavedGames hook: the saved games of
// the signed-in account a request acts for, kept under the account's
// pseudonymous player ID (never its email), so one player can never reach
// another's. Each save, open and delete is recorded by player and game ID
// only, and each history read by player, with no game content. It is not activity and takes no place.
func (r *Registry) SavedGames(ctx context.Context, extra *mcp.RequestExtra) (savedgames.Player, error) {
	if extra == nil {
		return nil, errSignIn
	}
	acct, ok := hostauth.AccountFromToken(extra.TokenInfo)
	if !ok {
		return nil, errSignIn
	}
	if r.cfg.Saved == nil {
		return nil, errors.New("saved games are not kept on this playmat")
	}
	id := r.cfg.Recorder.ID(acct.PlayerKey())
	if id == "" {
		return nil, errors.New("saved games are not kept on this playmat")
	}
	games, err := r.cfg.Saved.For(id)
	if err != nil {
		return nil, err
	}
	return recordedPlayer{Player: games, rec: r.cfg.Recorder, email: acct.PlayerKey()}, nil
}

// recordedPlayer records each successful use of a player's saved games.
type recordedPlayer struct {
	savedgames.Player
	rec   *telemetry.Recorder
	email string
}

func (p recordedPlayer) record(ctx context.Context, name, game string) {
	p.rec.RecordContext(ctx, telemetry.Event{Name: name, Email: p.email, Game: game})
}

func (p recordedPlayer) Save(ctx context.Context, sg game.SavedGame) (savedgames.Entry, error) {
	e, err := p.Player.Save(ctx, sg)
	if err == nil {
		p.record(ctx, telemetry.GameSaved, e.ID)
	}
	return e, err
}

func (p recordedPlayer) Get(ctx context.Context, id string) (game.SavedGame, error) {
	sg, err := p.Player.Get(ctx, id)
	if err == nil {
		p.record(ctx, telemetry.GameOpened, sg.ID)
	}
	return sg, err
}

// History records history_read: the player read their findings. The
// summary a guide reads is not recorded.
func (p recordedPlayer) History(ctx context.Context, f savedgames.Filter) ([]savedgames.FindingRef, error) {
	refs, err := p.Player.History(ctx, f)
	if err == nil {
		p.record(ctx, telemetry.HistoryRead, "")
	}
	return refs, err
}

func (p recordedPlayer) Delete(ctx context.Context, id string) error {
	err := p.Player.Delete(ctx, id)
	if err == nil {
		p.record(ctx, telemetry.GameDeleted, id)
	}
	return err
}

func (p recordedPlayer) DeleteAll(ctx context.Context) (int, error) {
	n, err := p.Player.DeleteAll(ctx)
	if err == nil && n > 0 {
		p.record(ctx, telemetry.GameDeleted, "all")
	}
	return n, err
}
