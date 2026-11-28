// Package savedgames keeps each player's saved games in a private object
// store: one file per game at <Prefix><player>/<game id>.json, plus a small
// per-player index (<Prefix><player>/index.json) of what a listing shows,
// so listing never reads every game. The game files are the truth; the
// index is a cache, rebuilt from them whenever it is missing or unreadable.
//
// The hosted playmat keeps games in the shared Spaces bucket under each
// player's pseudonymous ID and sweeps games unused for Keep; the desktop
// keeps them in a folder on the player's own computer (DirStore) and never
// sweeps.
package savedgames

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/nicholasjackson/tcgreplay/internal/game"
	"github.com/nicholasjackson/tcgreplay/internal/spaces"
	"github.com/nicholasjackson/tcgreplay/internal/state"
)

// Prefix is where saved games live in the store.
const Prefix = "saved-games/"

// DefaultKeep is how long the hosted playmat keeps a saved game after it
// was last saved or opened.
const DefaultKeep = 365 * 24 * time.Hour

const (
	sweepFirst = time.Minute
	sweepEvery = time.Hour
	indexName  = "index.json"
)

// Store is the private object store games are kept in: a *spaces.Client,
// or a DirStore on the desktop.
type Store interface {
	Put(ctx context.Context, key string, body []byte, o spaces.PutOptions) error
	Get(ctx context.Context, key string) ([]byte, error)
	List(ctx context.Context, prefix, token string) (spaces.ListPage, error)
	Delete(ctx context.Context, keys []string) error
}

// Entry is one saved game as a listing shows it.
type Entry struct {
	ID       string                `json:"id"`
	Saved    time.Time             `json:"saved"`
	Source   string                `json:"source,omitempty"`
	Owner    state.Seat            `json:"owner"`
	Labels   map[state.Seat]string `json:"labels,omitempty"`
	Result   state.Seat            `json:"result,omitempty"`
	Findings int                   `json:"findings"`
}

// indexVersion is the index format; an index of another version is
// rebuilt from the game files.
const indexVersion = 2

// index is a player's index file: each game's listing entry and its
// structured findings, so the list, the history and the summary never
// read the game files.
type index struct {
	Version int          `json:"version"`
	Games   []indexEntry `json:"games"`
}

type indexEntry struct {
	Entry
	Refs []FindingRef `json:"refs,omitempty"`
}

// ErrNotFound means the player has no saved game with that id.
var ErrNotFound = errors.New("no saved game has that id")

// Service saves, lists, opens, deletes and expires saved games.
type Service struct {
	Store Store
	// Now is the clock; nil means time.Now.
	Now func() time.Time
	// Keep is how long Sweep keeps a game after its last save or open;
	// zero means DefaultKeep.
	Keep time.Duration
	// Logf logs sweeps; nil means log.Printf.
	Logf func(format string, args ...any)

	mu      sync.Mutex
	players map[string]*sync.Mutex
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *Service) keep() time.Duration {
	if s.Keep > 0 {
		return s.Keep
	}
	return DefaultKeep
}

func (s *Service) logf(format string, args ...any) {
	if s.Logf != nil {
		s.Logf(format, args...)
		return
	}
	log.Printf(format, args...)
}

// lock serialises index writes for one player in this process.
func (s *Service) lock(player string) *sync.Mutex {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.players == nil {
		s.players = map[string]*sync.Mutex{}
	}
	m := s.players[player]
	if m == nil {
		m = &sync.Mutex{}
		s.players[player] = m
	}
	return m
}

// playerRe is a player key: the hosted pseudonymous ID (p_<16 hex>) or the
// desktop's single local player.
var playerRe = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

// Player is what the playmat's tools use: one player's saved games. Games
// implements it; the hosted playmat wraps it to record each use.
type Player interface {
	// Save creates the game or replaces its earlier save (same id).
	Save(ctx context.Context, sg game.SavedGame) (Entry, error)
	// List returns the saved games, newest save first.
	List(ctx context.Context) ([]Entry, error)
	// History returns the structured findings across the saved games
	// that match f, newest first.
	History(ctx context.Context, f Filter) ([]FindingRef, error)
	// Summary is a short summary of the player's recurring mistakes and
	// recent principles for a review or drill: "" with no findings, never
	// more than MaxSummary characters.
	Summary(ctx context.Context) (string, error)
	// Get returns a saved game, counting as use; ErrNotFound if none.
	Get(ctx context.Context, id string) (game.SavedGame, error)
	// Delete deletes one saved game; ErrNotFound if none.
	Delete(ctx context.Context, id string) error
	// DeleteAll deletes every saved game and returns how many.
	DeleteAll(ctx context.Context) (int, error)
}

// Games is one player's saved games in the service's store.
type Games struct {
	s   *Service
	key string
}

var _ Player = (*Games)(nil)

// For returns player's saved games. player must be a store-safe key.
func (s *Service) For(player string) (*Games, error) {
	if !playerRe.MatchString(player) {
		return nil, fmt.Errorf("savedgames: invalid player key")
	}
	return &Games{s: s, key: player}, nil
}

func (p *Games) dir() string { return Prefix + p.key + "/" }

// gameKey is the store key of game id, or "" for a malformed id: only a
// validated id ever becomes part of a key.
func (p *Games) gameKey(id string) string {
	if !game.ValidSavedID(id) {
		return ""
	}
	return p.dir() + id + ".json"
}

func entryOf(sg game.SavedGame) Entry {
	return Entry{ID: sg.ID, Saved: sg.Saved, Source: sg.Source, Owner: sg.Owner, Labels: sg.Labels, Result: sg.Result, Findings: sg.Findings}
}

// Save stores sg, creating the game or replacing the earlier save with the
// same id, and returns its listing entry.
func (p *Games) Save(ctx context.Context, sg game.SavedGame) (Entry, error) {
	k := p.gameKey(sg.ID)
	if k == "" {
		return Entry{}, fmt.Errorf("savedgames: invalid game id %q", sg.ID)
	}
	b, err := sg.JSON()
	if err != nil {
		return Entry{}, err
	}
	mu := p.s.lock(p.key)
	mu.Lock()
	defer mu.Unlock()
	if err := p.s.Store.Put(ctx, k, b, spaces.PutOptions{ContentType: "application/json"}); err != nil {
		return Entry{}, fmt.Errorf("savedgames: save: %w", err)
	}
	e := entryOf(sg)
	idx, err := p.index(ctx)
	if err != nil {
		return e, nil // the game is saved; the index rebuilds on the next read
	}
	idx.Games = slices.DeleteFunc(idx.Games, func(x indexEntry) bool { return x.ID == sg.ID })
	idx.Games = append(idx.Games, indexOf(sg))
	p.writeIndex(ctx, idx)
	return e, nil
}

// List returns the player's saved games, newest save first.
func (p *Games) List(ctx context.Context) ([]Entry, error) {
	mu := p.s.lock(p.key)
	mu.Lock()
	defer mu.Unlock()
	idx, err := p.index(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, len(idx.Games))
	for i, g := range sorted(idx.Games) {
		out[i] = g.Entry
	}
	return out, nil
}

// sorted returns es newest save first.
func sorted(es []indexEntry) []indexEntry {
	out := slices.Clone(es)
	slices.SortStableFunc(out, func(a, b indexEntry) int {
		if c := b.Saved.Compare(a.Saved); c != 0 {
			return c
		}
		return strings.Compare(b.ID, a.ID)
	})
	return out
}

// Get returns saved game id. Reading it counts as using it: the file is
// written again, which restarts its retention.
func (p *Games) Get(ctx context.Context, id string) (game.SavedGame, error) {
	k := p.gameKey(id)
	if k == "" {
		return game.SavedGame{}, ErrNotFound
	}
	b, err := p.s.Store.Get(ctx, k)
	if errors.Is(err, spaces.ErrNotFound) {
		return game.SavedGame{}, ErrNotFound
	}
	if err != nil {
		return game.SavedGame{}, fmt.Errorf("savedgames: open: %w", err)
	}
	sg, err := game.ParseSaved(b)
	if err != nil {
		return game.SavedGame{}, err
	}
	if err := p.s.Store.Put(ctx, k, b, spaces.PutOptions{ContentType: "application/json"}); err != nil {
		p.s.logf("warning: saved games: could not mark %s as used: %v", id, err)
	}
	return sg, nil
}

// Delete deletes saved game id.
func (p *Games) Delete(ctx context.Context, id string) error {
	k := p.gameKey(id)
	if k == "" {
		return ErrNotFound
	}
	mu := p.s.lock(p.key)
	mu.Lock()
	defer mu.Unlock()
	idx, err := p.index(ctx)
	if err != nil {
		return err
	}
	n := len(idx.Games)
	idx.Games = slices.DeleteFunc(idx.Games, func(x indexEntry) bool { return x.ID == id })
	if len(idx.Games) == n {
		return ErrNotFound
	}
	if err := p.s.Store.Delete(ctx, []string{k}); err != nil {
		return fmt.Errorf("savedgames: delete: %w", err)
	}
	p.writeIndex(ctx, idx)
	return nil
}

// DeleteAll deletes every saved game of the player, and the index, and
// returns how many games it deleted.
func (p *Games) DeleteAll(ctx context.Context) (int, error) {
	mu := p.s.lock(p.key)
	mu.Lock()
	defer mu.Unlock()
	keys, _, err := p.s.list(ctx, p.dir())
	if err != nil {
		return 0, err
	}
	if len(keys) == 0 {
		return 0, nil
	}
	games := 0
	for _, k := range keys {
		if !strings.HasSuffix(k, "/"+indexName) {
			games++
		}
	}
	if err := p.s.Store.Delete(ctx, keys); err != nil {
		return 0, fmt.Errorf("savedgames: delete: %w", err)
	}
	return games, nil
}

// index reads the player's index, rebuilding it from the game files when
// it is missing or unreadable. Call with the player's lock held.
func (p *Games) index(ctx context.Context) (index, error) {
	b, err := p.s.Store.Get(ctx, p.dir()+indexName)
	if err == nil {
		var idx index
		if json.Unmarshal(b, &idx) == nil && idx.Version == indexVersion {
			return idx, nil
		}
	} else if !errors.Is(err, spaces.ErrNotFound) {
		return index{}, fmt.Errorf("savedgames: read index: %w", err)
	}
	return p.rebuild(ctx)
}

// rebuild builds the index from the game files and writes it.
func (p *Games) rebuild(ctx context.Context) (index, error) {
	keys, _, err := p.s.list(ctx, p.dir())
	if err != nil {
		return index{}, err
	}
	idx := index{Version: indexVersion, Games: []indexEntry{}}
	for _, k := range keys {
		id := strings.TrimSuffix(strings.TrimPrefix(k, p.dir()), ".json")
		if p.gameKey(id) != k {
			continue
		}
		b, err := p.s.Store.Get(ctx, k)
		if err != nil {
			continue
		}
		sg, err := game.ParseSaved(b)
		if err != nil {
			p.s.logf("warning: saved games: skipping unreadable %s: %v", id, err)
			continue
		}
		idx.Games = append(idx.Games, indexOf(sg))
	}
	p.writeIndex(ctx, idx)
	return idx, nil
}

func (p *Games) writeIndex(ctx context.Context, idx index) {
	idx.Version = indexVersion
	idx.Games = sorted(idx.Games)
	b, err := json.Marshal(idx)
	if err == nil {
		err = p.s.Store.Put(ctx, p.dir()+indexName, b, spaces.PutOptions{ContentType: "application/json"})
	}
	if err != nil {
		p.s.logf("warning: saved games: could not write an index: %v", err)
	}
}

// list returns every key under prefix, with the last-modified times the
// store reported.
func (s *Service) list(ctx context.Context, prefix string) ([]string, map[string]time.Time, error) {
	var keys []string
	mod := map[string]time.Time{}
	for token := ""; ; {
		page, err := s.Store.List(ctx, prefix, token)
		if err != nil {
			return nil, nil, fmt.Errorf("savedgames: list: %w", err)
		}
		keys = append(keys, page.Keys...)
		for k, t := range page.Modified {
			mod[k] = t
		}
		if page.Next == "" {
			return keys, mod, nil
		}
		token = page.Next
	}
}

// Sweep deletes the games last saved or opened longer ago than Keep, and
// takes them out of their players' indexes, and returns how many it
// deleted. A game the store lists without a modification time is kept.
// Only the hosted playmat sweeps.
func (s *Service) Sweep(ctx context.Context) (int, error) {
	keys, mod, err := s.list(ctx, Prefix)
	if err != nil {
		return 0, err
	}
	cutoff := s.now().Add(-s.keep())
	byPlayer := map[string][]string{}
	for _, k := range keys {
		rest := strings.TrimPrefix(k, Prefix)
		player, file, ok := strings.Cut(rest, "/")
		if !ok || file == indexName || !strings.HasSuffix(file, ".json") {
			continue
		}
		if t, ok := mod[k]; ok && t.Before(cutoff) {
			byPlayer[player] = append(byPlayer[player], k)
		}
	}
	deleted := 0
	for player, old := range byPlayer {
		p, err := s.For(player)
		if err != nil {
			continue
		}
		mu := s.lock(player)
		mu.Lock()
		err = s.Store.Delete(ctx, old)
		if err == nil {
			deleted += len(old)
			// Rebuilding from what is left drops the deleted games.
			_, err = p.rebuild(ctx)
		}
		mu.Unlock()
		if err != nil {
			return deleted, err
		}
	}
	return deleted, nil
}

// Run sweeps a minute after start-up and then every hour, until ctx is
// done.
func (s *Service) Run(ctx context.Context) {
	t := time.NewTimer(sweepFirst)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			n, err := s.Sweep(ctx)
			switch {
			case err != nil:
				s.logf("warning: saved games: sweep failed: %v", err)
			case n > 0:
				s.logf("saved games: deleted %d unused for more than %s", n, s.keep())
			}
			t.Reset(sweepEvery)
		}
	}
}
