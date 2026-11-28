package savedgames

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/nicholasjackson/tcgreplay/internal/game"
	"github.com/nicholasjackson/tcgreplay/internal/spaces"
	"github.com/nicholasjackson/tcgreplay/internal/spaces/spacestest"
	"github.com/nicholasjackson/tcgreplay/internal/state"
	"github.com/nicholasjackson/tcgreplay/internal/store"
)

// backend is a store under test, with a way to age an object and to tell
// whether it is private.
type backend struct {
	name    string
	store   Store
	age     func(key string, t time.Time)
	private func(key string) bool
}

func backends(t *testing.T) []backend {
	t.Helper()
	sp := spacestest.New(t)
	dir := t.TempDir()
	return []backend{
		{"spaces", sp.Client(t), sp.SetModified, func(k string) bool { return !sp.Public(k) }},
		{"dir", DirStore{Root: dir}, func(k string, at time.Time) {
			if err := os.Chtimes(filepath.Join(dir, filepath.FromSlash(k)), at, at); err != nil {
				t.Fatal(err)
			}
		}, func(k string) bool {
			info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(k)))
			return err == nil && info.Mode().Perm()&0o077 == 0
		}},
	}
}

func forEachBackend(t *testing.T, f func(t *testing.T, b backend)) {
	for _, b := range backends(t) {
		t.Run(b.name, func(t *testing.T) { f(t, b) })
	}
}

// saved is a minimal saved game with id, saved at the given time.
func saved(id string, at time.Time, findings int, opp string) game.SavedGame {
	return game.SavedGame{
		Version: game.SavedGameVersion, ID: id, Saved: at, Source: "import", Mode: game.ModeReview,
		Owner: state.P1, Labels: map[state.Seat]string{state.P1: "Mega Lucario ex", state.P2: opp},
		Result: state.P2, Findings: findings,
		Log: store.Snapshot{Header: store.Header{Schema: store.Schema, Game: id, Source: "import"}, Branches: map[string]int{"main": 0}, Current: "main"},
	}
}

const (
	idA = "sg-20261101-0000000a"
	idB = "sg-20261102-0000000b"
	idC = "sg-20261103-0000000c"
)

var day = time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)

func TestSaveListUpdate(t *testing.T) {
	forEachBackend(t, func(t *testing.T, b backend) {
		ctx := context.Background()
		p, err := (&Service{Store: b.store}).For("p_0123456789abcdef")
		if err != nil {
			t.Fatal(err)
		}
		if es, err := p.List(ctx); err != nil || len(es) != 0 {
			t.Fatalf("empty list = %v, %v", es, err)
		}
		for _, sg := range []game.SavedGame{saved(idA, day, 1, "Dragapult ex"), saved(idB, day.Add(time.Hour), 0, "Gardevoir ex")} {
			if _, err := p.Save(ctx, sg); err != nil {
				t.Fatal(err)
			}
		}
		// Saving the same game again leaves one entry with the later content.
		e, err := p.Save(ctx, saved(idA, day.Add(2*time.Hour), 3, "Dragapult ex"))
		if err != nil || e.Findings != 3 {
			t.Fatalf("re-save = %+v, %v", e, err)
		}
		es, err := p.List(ctx)
		if err != nil {
			t.Fatal(err)
		}
		want := []Entry{
			{ID: idA, Saved: day.Add(2 * time.Hour), Source: "import", Owner: state.P1, Labels: map[state.Seat]string{state.P1: "Mega Lucario ex", state.P2: "Dragapult ex"}, Result: state.P2, Findings: 3},
			{ID: idB, Saved: day.Add(time.Hour), Source: "import", Owner: state.P1, Labels: map[state.Seat]string{state.P1: "Mega Lucario ex", state.P2: "Gardevoir ex"}, Result: state.P2, Findings: 0},
		}
		if !reflect.DeepEqual(es, want) {
			t.Errorf("list = %+v\nwant %+v", es, want)
		}
		got, err := p.Get(ctx, idA)
		if err != nil || got.Findings != 3 || got.ID != idA {
			t.Errorf("get = %+v, %v", got, err)
		}
		k := Prefix + "p_0123456789abcdef/" + idA + ".json"
		if !b.private(k) || !b.private(Prefix+"p_0123456789abcdef/index.json") {
			t.Error("a saved game or index is not private")
		}
	})
}

func TestGetCountsAsUseAndDelete(t *testing.T) {
	forEachBackend(t, func(t *testing.T, b backend) {
		ctx := context.Background()
		// The stores stamp real write times, so the clock is the real one.
		svc := &Service{Store: b.store}
		p, _ := svc.For("local")
		long := time.Now().Add(-400 * 24 * time.Hour)
		for _, id := range []string{idA, idB, idC} {
			if _, err := p.Save(ctx, saved(id, day, 0, "x")); err != nil {
				t.Fatal(err)
			}
			b.age(Prefix+"local/"+id+".json", long)
		}
		// Opening A writes it again, restarting its retention.
		if _, err := p.Get(ctx, idA); err != nil {
			t.Fatal(err)
		}
		n, err := svc.Sweep(ctx)
		if err != nil || n != 2 {
			t.Fatalf("sweep deleted %d, %v; want 2", n, err)
		}
		es, _ := p.List(ctx)
		if len(es) != 1 || es[0].ID != idA {
			t.Fatalf("after sweep list = %+v, want only the opened game", es)
		}
		if _, err := p.Get(ctx, idB); !errors.Is(err, ErrNotFound) {
			t.Errorf("swept game still opens: %v", err)
		}
		if err := p.Delete(ctx, idA); err != nil {
			t.Fatal(err)
		}
		if err := p.Delete(ctx, idA); !errors.Is(err, ErrNotFound) {
			t.Errorf("deleting a deleted game: %v", err)
		}
		if es, _ := p.List(ctx); len(es) != 0 {
			t.Errorf("list after delete = %+v", es)
		}
	})
}

// TestSweepKeepsRecent runs the 12-month boundary on both stores.
func TestSweepKeepsRecent(t *testing.T) {
	forEachBackend(t, func(t *testing.T, b backend) {
		ctx := context.Background()
		svc := &Service{Store: b.store}
		p, _ := svc.For("p_1")
		now := time.Now()
		for _, id := range []string{idA, idB, idC} {
			if _, err := p.Save(ctx, saved(id, day, 0, "x")); err != nil {
				t.Fatal(err)
			}
		}
		b.age(Prefix+"p_1/"+idA+".json", now.Add(-364*24*time.Hour)) // used within 12 months
		b.age(Prefix+"p_1/"+idB+".json", now.Add(-366*24*time.Hour)) // unused for over 12 months
		n, err := svc.Sweep(ctx)
		if err != nil || n != 1 {
			t.Fatalf("sweep deleted %d, %v; want 1", n, err)
		}
		es, _ := p.List(ctx)
		var ids []string
		for _, e := range es {
			ids = append(ids, e.ID)
		}
		if !reflect.DeepEqual(ids, []string{idC, idA}) {
			t.Errorf("after sweep list = %v, want [%s %s]", ids, idC, idA)
		}
		if _, err := p.Get(ctx, idB); !errors.Is(err, ErrNotFound) {
			t.Errorf("the old game still opens: %v", err)
		}
	})
}

// TestSweepKeepsRecentAndUntimed: the shared store can list an object
// without a time (the folder store always has one); such a game is kept.
func TestSweepKeepsRecentAndUntimed(t *testing.T) {
	sp := spacestest.New(t)
	ctx := context.Background()
	now := day.Add(366 * 24 * time.Hour)
	svc := &Service{Store: sp.Client(t), Now: func() time.Time { return now }}
	p, _ := svc.For("p_1")
	for _, id := range []string{idA, idB, idC} {
		if _, err := p.Save(ctx, saved(id, day, 0, "x")); err != nil {
			t.Fatal(err)
		}
	}
	sp.SetModified(Prefix+"p_1/"+idA+".json", now.Add(-364*24*time.Hour)) // recent enough
	sp.SetModified(Prefix+"p_1/"+idB+".json", now.Add(-366*24*time.Hour)) // too old
	sp.SetModified(Prefix+"p_1/"+idC+".json", now.Add(-400*24*time.Hour)) // too old, but listed without a time
	sp.OmitModified(Prefix + "p_1/" + idC + ".json")
	n, err := svc.Sweep(ctx)
	if err != nil || n != 1 {
		t.Fatalf("sweep deleted %d, %v; want 1", n, err)
	}
	if got := sp.Keys(Prefix); !reflect.DeepEqual(got, []string{Prefix + "p_1/index.json", Prefix + "p_1/" + idA + ".json", Prefix + "p_1/" + idC + ".json"}) {
		t.Errorf("keys after sweep = %v", got)
	}
	es, _ := p.List(ctx)
	if len(es) != 2 {
		t.Errorf("list after sweep = %+v", es)
	}
}

func TestDeleteAll(t *testing.T) {
	forEachBackend(t, func(t *testing.T, b backend) {
		ctx := context.Background()
		svc := &Service{Store: b.store}
		p, _ := svc.For("p_a")
		other, _ := svc.For("p_b")
		for _, id := range []string{idA, idB} {
			p.Save(ctx, saved(id, day, 0, "x"))
		}
		other.Save(ctx, saved(idC, day, 0, "x"))
		if n, err := p.DeleteAll(ctx); err != nil || n != 2 {
			t.Fatalf("delete all = %d, %v; want 2", n, err)
		}
		if es, _ := p.List(ctx); len(es) != 0 {
			t.Errorf("list after delete all = %+v", es)
		}
		if es, _ := other.List(ctx); len(es) != 1 {
			t.Errorf("another player's games were touched: %+v", es)
		}
		if n, err := p.DeleteAll(ctx); err != nil || n != 0 {
			t.Errorf("second delete all = %d, %v", n, err)
		}
	})
}

func TestIndexRebuilds(t *testing.T) {
	forEachBackend(t, func(t *testing.T, b backend) {
		ctx := context.Background()
		svc := &Service{Store: b.store, Logf: func(string, ...any) {}}
		p, _ := svc.For("p_a")
		p.Save(ctx, saved(idA, day, 1, "x"))
		p.Save(ctx, saved(idB, day.Add(time.Hour), 2, "y"))
		ik := Prefix + "p_a/index.json"
		want, _ := p.List(ctx)
		// Missing.
		if err := b.store.Delete(ctx, []string{ik}); err != nil {
			t.Fatal(err)
		}
		if got, err := p.List(ctx); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("after the index was deleted: %+v, %v", got, err)
		}
		// Corrupt, with a stray unreadable game file beside the real ones.
		b.store.Put(ctx, ik, []byte("{not json"), spacesOpts)
		b.store.Put(ctx, Prefix+"p_a/"+idC+".json", []byte("garbage"), spacesOpts)
		if got, err := p.List(ctx); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("after the index was corrupted: %+v, %v", got, err)
		}
	})
}

func TestKeysRefuseMalformedIDs(t *testing.T) {
	forEachBackend(t, func(t *testing.T, b backend) {
		ctx := context.Background()
		svc := &Service{Store: b.store}
		p, _ := svc.For("p_a")
		for _, id := range []string{"", "../x", "sg-20261101-0000000a/../../y", "index", "sg-2026-1", "SG-20261101-0000000A", "sg-20261101-0000000a.json"} {
			if _, err := p.Save(ctx, saved(id, day, 0, "x")); err == nil {
				t.Errorf("saved under id %q", id)
			}
			if _, err := p.Get(ctx, id); !errors.Is(err, ErrNotFound) {
				t.Errorf("get %q: %v", id, err)
			}
			if err := p.Delete(ctx, id); !errors.Is(err, ErrNotFound) {
				t.Errorf("delete %q: %v", id, err)
			}
		}
		for _, player := range []string{"", "../p", "P_A", "p/a", strings.Repeat("a", 65)} {
			if _, err := svc.For(player); err == nil {
				t.Errorf("player key %q accepted", player)
			}
		}
	})
}

func TestDirStoreRefusesEscapingKeys(t *testing.T) {
	d := DirStore{Root: t.TempDir()}
	ctx := context.Background()
	for _, k := range []string{"", "/etc/passwd", "../x", "a/../../x", "a//b", `a\b`, "a/.tmp-x"} {
		if err := d.Put(ctx, k, []byte("x"), spacesOpts); err == nil {
			t.Errorf("put %q accepted", k)
		}
		if _, err := d.Get(ctx, k); err == nil {
			t.Errorf("get %q accepted", k)
		}
	}
	// A missing folder lists as empty.
	page, err := DirStore{Root: filepath.Join(t.TempDir(), "none")}.List(ctx, Prefix, "")
	if err != nil || len(page.Keys) != 0 {
		t.Errorf("missing folder list = %+v, %v", page, err)
	}
}

var spacesOpts = spaces.PutOptions{ContentType: "application/json"}
