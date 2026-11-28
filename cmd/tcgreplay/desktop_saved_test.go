package main

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// desktopTools are the tools the desktop lists: the 45 it offered before
// the ChatGPT submission work (pinned in internal/mcpserver), plus the
// saved-game tools (with get_history), which the desktop always has.
var desktopTools = []string{
	"add_effect", "annotate", "attach", "attack", "bench", "card_text",
	"checkout", "coin_flip", "delete_saved_game", "draw", "end_action", "end_turn", "evolve",
	"get_history", "get_log", "get_profile", "get_record", "get_state", "get_warnings",
	"guide", "import_log", "knock_out", "list_branches", "look_top", "move",
	"mulligan", "new_game", "open_saved_game", "ping", "place_active", "place_damage",
	"play_trainer", "remove_effect", "retreat", "reveal", "rewind",
	"sample_hidden", "save_game", "saved_games", "search_deck", "set_condition", "set_mode",
	"set_opponent_deck", "shuffle", "start_game", "switch", "take_prize",
	"undo", "use_ability", "wait_for_turn",
}

// desktopSessionIn is desktopSession with the data directory given.
func desktopSessionIn(t *testing.T, dataDir string) *mcp.ClientSession {
	t.Helper()
	_, srv := newServer(config{dataDir: dataDir, cacheDir: t.TempDir(), seat: "p2", offline: true}, "", nil)
	st, ct := mcp.NewInMemoryTransports()
	if _, err := srv.Connect(context.Background(), st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "desktop-test"}, nil).Connect(context.Background(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

// TestDesktopToolList: the desktop lists exactly its 45 tools and the five
// saved-game tools.
func TestDesktopToolList(t *testing.T) {
	var got []string
	for tool, err := range desktopSession(t).Tools(context.Background(), nil) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, tool.Name)
	}
	sort.Strings(got)
	if !reflect.DeepEqual(got, desktopTools) {
		t.Errorf("desktop tools:\n got %v\nwant %v", got, desktopTools)
	}
}

// TestDesktopSavedGames: on the desktop a game is saved as a file in the
// data directory, listed, opened again from a fresh start of the app, and
// deleted; a file not touched for over a year is still listed, since the
// desktop never expires saved games; and nothing is recorded.
func TestDesktopSavedGames(t *testing.T) {
	logs := captureLog(t)
	dataDir := t.TempDir()
	cs := desktopSessionIn(t, dataDir)
	importTestGame(t, cs)
	id := savedIDRe.FindString(callTool(t, cs, "save_game", map[string]any{"my_deck": "Mega Lucario ex"}))
	if id == "" {
		t.Fatal("save_game gave no id")
	}
	file := filepath.Join(dataDir, "saved-games", "local", id+".json")
	body, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("saved file: %v", err)
	}
	if strings.Contains(string(body), "LeDjo23") {
		t.Error("the saved file names the opponent")
	}
	// A year and a half untouched: still kept.
	old := time.Now().Add(-18 * 30 * 24 * time.Hour)
	if err := os.Chtimes(file, old, old); err != nil {
		t.Fatal(err)
	}

	// A fresh start of the app (a new server on the same data directory).
	cs2 := desktopSessionIn(t, dataDir)
	if list := callTool(t, cs2, "saved_games", nil); !strings.HasPrefix(list, "{\n  \"summary\": \"1 saved game.") || !strings.Contains(list, id) {
		t.Fatalf("list after restart: %s", list)
	}
	if out := callTool(t, cs2, "open_saved_game", map[string]any{"id": id}); !strings.Contains(out, id) || strings.Contains(out, `"board"`) {
		t.Errorf("open on the desktop: %s", out)
	}
	callTool(t, cs2, "delete_saved_game", map[string]any{"id": id})
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Errorf("deleted file still there: %v", err)
	}
	for _, leak := range []string{"game_saved", "game_opened", "game_deleted"} {
		if strings.Contains(logs.String(), leak) {
			t.Errorf("the desktop recorded %s", leak)
		}
	}
}
