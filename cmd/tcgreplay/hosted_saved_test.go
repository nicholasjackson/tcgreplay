package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nicholasjackson/tcgreplay/internal/hostauth/hostauthtest"
	"github.com/nicholasjackson/tcgreplay/internal/savedgames"
)

// importTestGame imports the donk test game on cs.
func importTestGame(t *testing.T, cs *mcp.ClientSession) {
	t.Helper()
	deck, err := os.ReadFile(testDeckPath)
	if err != nil {
		t.Fatal(err)
	}
	log, err := os.ReadFile(testLogPath)
	if err != nil {
		t.Fatal(err)
	}
	callTool(t, cs, "import_log", map[string]any{"log": string(log), "deck": string(deck)})
}

// toolError calls a tool that must fail and returns its message.
func toolError(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) string {
	t.Helper()
	res, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		return err.Error()
	}
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	if !res.IsError {
		t.Fatalf("%s %v succeeded: %s", name, args, b.String())
	}
	return b.String()
}

var savedIDRe = regexp.MustCompile(`sg-\d{8}-[0-9a-f]{8}`)

// TestHostedSavedGamesArePrivate: on the hosted playmat with the shared
// store, a player's saved game is a private object under their player ID
// (never their email); another signed-in player can neither list, open
// nor delete it by its id; each save, open and delete is recorded with the
// player and game IDs and nothing else; and the admin page shows none of
// it.
func TestHostedSavedGamesArePrivate(t *testing.T) {
	captureLog(t)
	h := startHostedAdmin(t, true, false)
	h.g.SetAccount(userA)
	csA := h.connect(t)
	importTestGame(t, csA)
	out := callTool(t, csA, "save_game", map[string]any{"my_deck": "Mega Lucario ex", "opp_deck": "Alakazam"})
	id := savedIDRe.FindString(out)
	if id == "" {
		t.Fatalf("save_game gave no id: %s", out)
	}
	playerA := h.reg.Recorder().ID(userA.Email)
	keys := h.srv.Keys(savedgames.Prefix)
	wantKey := savedgames.Prefix + playerA + "/" + id + ".json"
	found := false
	for _, k := range keys {
		if strings.Contains(k, userA.Email) || strings.Contains(k, userA.ID) {
			t.Errorf("key %q names the account", k)
		}
		if h.srv.Public(k) {
			t.Errorf("key %q is public", k)
		}
		found = found || k == wantKey
	}
	if !found {
		t.Fatalf("keys %v lack %s", keys, wantKey)
	}
	body, _ := h.srv.Object(wantKey)
	if strings.Contains(string(body), userA.Email) || strings.Contains(string(body), "LeDjo23") {
		t.Error("the saved game names the account's email or the opponent")
	}
	if !strings.Contains(callTool(t, csA, "saved_games", nil), id) {
		t.Error("the owner's list lacks the game")
	}

	// Another player cannot reach it by its id.
	h.g.SetAccount(userB)
	csB := h.connect(t)
	if list := callTool(t, csB, "saved_games", nil); strings.Contains(list, id) || !strings.Contains(list, "No saved games yet") {
		t.Errorf("another player's list: %s", list)
	}
	for _, tool := range []string{"open_saved_game", "delete_saved_game"} {
		if msg := toolError(t, csB, tool, map[string]any{"id": id}); !strings.Contains(msg, "no saved game has that id") {
			t.Errorf("%s by another player: %s", tool, msg)
		}
	}
	callTool(t, csB, "delete_saved_game", map[string]any{"all": true})
	if _, ok := h.srv.Object(wantKey); !ok {
		t.Fatal("another player's delete all removed the game")
	}

	// The owner opens and deletes it.
	h.g.SetAccount(userA)
	csA = h.connect(t)
	if out := callTool(t, csA, "open_saved_game", map[string]any{"id": id}); !strings.Contains(out, `"board"`) {
		t.Errorf("open result has no board link: %s", out)
	}
	callTool(t, csA, "delete_saved_game", map[string]any{"id": id})
	if _, ok := h.srv.Object(wantKey); ok {
		t.Error("the deleted game is still stored")
	}

	// One record per save, open and delete, with only the IDs.
	var mine []map[string]string
	for _, r := range eventRecords(t, h.events.String()) {
		switch r["event"] {
		case "game_saved", "game_opened", "game_deleted":
			if r["player"] == playerA {
				mine = append(mine, r)
			} else if r["game"] != "all" {
				t.Errorf("record for another player names a game: %v", r)
			}
		}
	}
	if len(mine) != 3 || mine[0]["event"] != "game_saved" || mine[1]["event"] != "game_opened" || mine[2]["event"] != "game_deleted" {
		t.Fatalf("records %v, want saved, opened, deleted", mine)
	}
	for _, r := range mine {
		for k := range r {
			switch k {
			case "time", "level", "event", "player", "game":
			default:
				t.Errorf("record %v carries %s", r, k)
			}
		}
		if r["game"] != id {
			t.Errorf("record %v, want game %s", r, id)
		}
	}
	if strings.Contains(h.events.String(), userA.Email) {
		t.Error("a record names the email")
	}

	// The admin page shows no saved games.
	h.g.SetAccount(hostauthtest.DefaultAccount)
	callTool(t, h.connect(t), "saved_games", nil)
	_, page := getWith(t, h.ts.URL+"/admin", h.cookie(t), nil)
	for _, leak := range []string{id, savedgames.Prefix, "saved game", "Mega Lucario ex"} {
		if strings.Contains(strings.ToLower(page), strings.ToLower(leak)) {
			t.Errorf("admin page shows %q", leak)
		}
	}
}

// TestHostedFindingSavesGame: a finding recorded on the hosted playmat
// saves the game for the player without being asked.
func TestHostedFindingSavesGame(t *testing.T) {
	captureLog(t)
	h := startHostedAdmin(t, true, false)
	h.g.SetAccount(userA)
	cs := h.connect(t)
	importTestGame(t, cs)
	out := callTool(t, cs, "annotate", map[string]any{"event_id": 3, "text": "Benched early", "category": "prize-trade", "verdict": "Mistake", "decision": "poor", "outcome": "bad", "principle": "Bench a Mega only when it attacks next turn"})
	id := savedIDRe.FindString(out)
	if id == "" {
		t.Fatalf("annotate did not save: %s", out)
	}
	var list struct {
		Games []struct {
			ID       string `json:"id"`
			Findings int    `json:"findings"`
		} `json:"games"`
	}
	if err := json.Unmarshal([]byte(callTool(t, cs, "saved_games", nil)), &list); err != nil || len(list.Games) != 1 || list.Games[0].ID != id || list.Games[0].Findings != 1 {
		t.Errorf("list after a finding: %+v, %v", list, err)
	}
}

// TestHostedWithoutStoreHasNoSavedGames: a playmat started without the
// shared store offers no saved-game tools and says so in its start-up log.
func TestHostedWithoutStoreHasNoSavedGames(t *testing.T) {
	logs := captureLog(t)
	h := startHostedAdmin(t, false, false)
	if !strings.Contains(logs.String(), "saved games: off (no shared store)") {
		t.Errorf("start-up log lacks the saved games line:\n%s", logs)
	}
	res, err := h.connect(t).ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range res.Tools {
		switch tool.Name {
		case "save_game", "saved_games", "open_saved_game", "delete_saved_game":
			t.Errorf("%s offered without the shared store", tool.Name)
		}
	}
	shared := captureLog(t)
	startHostedAdmin(t, true, false)
	if !strings.Contains(shared.String(), "saved games: kept privately per player in the shared store under saved-games/ for 12 months after last use") {
		t.Errorf("start-up log lacks the saved games line:\n%s", shared)
	}
}

// TestHostedHistoryRead: reading findings across saved games adds one
// history_read record naming only the player; reading a guide's summary
// adds none.
func TestHostedHistoryRead(t *testing.T) {
	captureLog(t)
	h := startHostedAdmin(t, true, false)
	h.g.SetAccount(userA)
	cs := h.connect(t)
	importTestGame(t, cs)
	callTool(t, cs, "annotate", map[string]any{"event_id": 3, "text": "Benched early", "category": "prize-trade", "verdict": "Mistake", "decision": "poor", "outcome": "bad", "principle": "Bench a Mega only when it attacks next turn"})
	if out := callTool(t, cs, "guide", map[string]any{"name": "review-game"}); !strings.Contains(out, "## This player's history") || !strings.Contains(out, "prize-trade: 1") {
		t.Errorf("review guide lacks the player's history: ...%s", out[max(0, len(out)-300):])
	}
	if out := callTool(t, cs, "get_history", map[string]any{"category": "prize-trade"}); !strings.Contains(out, `"count": 1`) {
		t.Errorf("history: %s", out)
	}
	var reads []map[string]string
	for _, r := range eventRecords(t, h.events.String()) {
		if r["event"] == "history_read" {
			reads = append(reads, r)
		}
	}
	if len(reads) != 1 {
		t.Fatalf("history_read records %v, want 1", reads)
	}
	for k := range reads[0] {
		switch k {
		case "time", "level", "event", "player":
		default:
			t.Errorf("history_read carries %s: %v", k, reads[0])
		}
	}
	if reads[0]["player"] != h.reg.Recorder().ID(userA.Email) {
		t.Errorf("history_read player %q", reads[0]["player"])
	}
}
