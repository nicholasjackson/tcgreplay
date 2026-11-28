package usergames

import (
	"context"
	"strings"
	"testing"

	"github.com/nicholasjackson/tcgreplay/internal/savedgames"
	"github.com/nicholasjackson/tcgreplay/internal/spaces/spacestest"
)

// TestSavedGamesHook: each signed-in account gets its own saved games,
// keyed by player ID; without a token, or without the service, the hook
// refuses.
func TestSavedGamesHook(t *testing.T) {
	r := newRegistry(t, t.TempDir(), nil)
	rec, _ := withRecorder(t, r)
	ctx := context.Background()
	if _, err := r.SavedGames(ctx, tokenExtra(alice.ID, alice.Email)); err == nil || !strings.Contains(err.Error(), "not kept") {
		t.Errorf("without the service: %v", err)
	}
	store := spacestest.New(t)
	r.cfg.Saved = &savedgames.Service{Store: store.Client(t)}
	if _, err := r.SavedGames(ctx, nil); err != errSignIn {
		t.Errorf("without a token: %v", err)
	}
	pa, err := r.SavedGames(ctx, tokenExtra(alice.ID, alice.Email))
	if err != nil {
		t.Fatal(err)
	}
	pb, err := r.SavedGames(ctx, tokenExtra(bob.ID, bob.Email))
	if err != nil {
		t.Fatal(err)
	}
	if n, err := pb.DeleteAll(ctx); err != nil || n != 0 {
		t.Fatalf("bob delete all = %d, %v", n, err)
	}
	if _, err := pa.List(ctx); err != nil {
		t.Fatal(err)
	}
	for _, k := range store.Keys(savedgames.Prefix) {
		if !strings.HasPrefix(k, savedgames.Prefix+rec.ID(alice.PlayerKey())+"/") || strings.Contains(k, alice.Email) {
			t.Errorf("key %q is not under alice's player ID", k)
		}
	}
}
