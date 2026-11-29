---
created_date: "2026-11-28"
document_status: final
closed_date: "2026-11-28"
---

# Test plan: saved games and findings

Manual checks for what the automated suites cannot cover. Restore fidelity, cross-player isolation, opponent-name removal and content-free usage records are covered by behavioural tests (`internal/game/saved_test.go`, `cmd/tcgreplay/hosted_saved_test.go`, `internal/savedgames/*_test.go`) and are not repeated here.

All Grafana queries run in Explore with the Loki data source. Records carry `event`, `player` (pseudonymous ID), and for saved games `game` (`sg-…`); tool calls carry `tool`. Loki keeps records 14 days, so each windowed metric is read in two-week slices and added up, or read from exported results.

## Success metrics

### 1. Saving on request

- **What:** of hosted players who import or play a game without reviewing it, at least one in five save a game on request, within four weeks of release.
- **How:** for each two-week slice after release:
  - Players who imported or played: `count by (player) (count_over_time({service_name="tcgreplay"} | event=~"import|new_game" [14d]))`.
  - Players who saved on request (the `save_game` tool, as opposed to the automatic save a finding triggers): `count by (player) (count_over_time({service_name="tcgreplay"} | event="tool_call" | tool="save_game" [14d]))`.
  - Exclude from both any player whose only saves came with findings: `{service_name="tcgreplay"} | event="tool_call" | tool="annotate"` in the same window marks a reviewing player; count a reviewing player only if they also called `save_game`.
- **Expected:** players with a `save_game` call ÷ importing or playing players who did not review ≥ 0.20 over the four weeks.
- **Who / when:** the maintainer, four weeks after the release reaches production.

### 2. Return use

- **What:** a quarter of players with saved games open one or read their history in a later session, within eight weeks.
- **How:** for each player with a `game_saved` record (`{service_name="tcgreplay"} | event="game_saved"`), note the UTC day of their first one. Then look for `{service_name="tcgreplay"} | event=~"game_opened|history_read" | player="p_…"` on a later UTC day. Read in two-week slices across the eight weeks.
- **Expected:** players with a later `game_opened` or `history_read` ÷ players with any `game_saved` ≥ 0.25.
- **Who / when:** the maintainer, eight weeks after release.

### 3. Summary used

- **What:** in at least 70% of sampled review sessions for players with findings, the assistant refers to an applicable recurring category from the player's summary.
- **How:** with a test account that has at least three saved games with findings in one category (record them with `annotate` and finding fields), start 10 fresh review sessions in Claude and ChatGPT against imported games where that category plausibly applies. In each, check the `guide` result ends with `## This player's history` and whether the assistant's key moments or closing principles name the recurring category ("your third sequencing finding").
- **Expected:** at least 7 of 10 sessions refer to the recurring category where it applies.
- **Who / when:** the maintainer, before announcing the feature, and again after any guide change.

### 4. No leaks in production

- **What:** zero incidents of one player reaching another's saved game, and zero opponent names in a saved game.
- **How:** monthly for the first three months:
  - Review player reports and issues for any cross-player access.
  - Spot-check five saved-game objects in the bucket by key only (do not read players' games beyond this check): `s3cmd ls s3://<bucket>/saved-games/ --recursive | head`, download five, and confirm with `grep -c '"Opponent"'` that the opponent name is replaced and the file names no other player (search for the importing player's own name only in `players.p1`).
- **Expected:** zero incidents; every sampled file names the opponent only as "Opponent".
- **Who / when:** the maintainer, monthly for three months after release.

## Manual reviews

### 5. Hosted smoke test with a real assistant

- **Where:** the deployed playmat, signed in with a test account, connected from Claude and from ChatGPT.
- **Steps:**
  1. Import a battle log with its decklist and ask for a review. Accept a key moment and let the assistant record a finding.
  2. Check the `annotate` result says `game saved as sg-…`, and the board shows the `Finding (…)` note at once.
  3. Start a new chat. Ask for your saved games: the reply opens with the count and how to delete.
  4. Open the game: the board shows it with its review branch and the finding note; hidden opponent cards stay hidden in the player's view.
  5. Ask for a replay drill: it picks the finding via `get_history` and opens the saved game.
  6. Delete the game, then delete all: the list says there are no saved games.
- **Pass:** every step behaves as described, and the start-up log on deploy shows `saved games: kept privately per player in the shared store under saved-games/ for 12 months after last use`.
- **Who / when:** the maintainer, right after the first production deploy.

### 6. Privacy page, terms and What's new

- **Where:** `/privacy` (sections "While you play", "Saved games", "How long it is kept", "Outside services", "Removing your data"), `/terms` ("Your games"), and `/docs/whats-new` (the 2026-11-28 entry).
- **Look for:** each statement matches the behaviour (saved automatically on a finding or on request, opponent's name replaced, private to the player, no admin view, 12 months after last use, delete one or all, desktop keeps them locally). The terms change was not in the plan and needs the maintainer's reading as a legal page.
- **Pass:** the maintainer agrees with every statement before release.
- **Who / when:** the maintainer, before release.

### 7. Refresh tools in ChatGPT and Claude

- **Where:** the connector settings of ChatGPT and Claude after deploy.
- **Look for:** the new tools `save_game`, `saved_games`, `open_saved_game`, `delete_saved_game` and `get_history`, and the `annotate` tool's new finding fields (`category`, `verdict`, `decision`, `outcome`, `better`, `principle`).
- **Pass:** both assistants list the new tools and fields after a refresh (see the chatgpt-tool-discovery gotcha).
- **Who / when:** the maintainer, after the production deploy.

### 8. Spaces reports last-modified times (the plan's open question)

- **Where:** the production (or a staging) Spaces bucket.
- **How:** list a few keys with any S3 tool, for example `s3cmd ls s3://<bucket>/saved-games/ --recursive` or `aws s3api list-objects-v2 --bucket <bucket> --prefix saved-games/ --endpoint-url https://<region>.digitaloceanspaces.com`, and look at each object's `LastModified`.
- **Pass:** every object has a `LastModified` in RFC 3339 form (for example `2026-11-28T15:04:05.000Z`). If it is missing, saved games never expire (the sweep keeps objects without a time): raise it before relying on the 12-month promise on the privacy page.
- **Who / when:** the maintainer, before release.
