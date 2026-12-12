---
tags: [testing, playwright, board, webui]
---

# Board and site browser-test tricks and traps

Found while implementing the board's shadcn restyle (spec `20261206135504-8c5d0aa4-interface-restyle`).

- **Answer one server verb from a test with `page.routeWebSocket`.** Route `/ws$/`, call `ws.connectToServer()`, and forward every message except the verb you want to fake. For that verb, `ws.send()` a `{type:'result', id, ...}` reply. Then reload the page so it connects through the route. `web/e2e/toasts.spec.js` uses this to show error, warning and plain toasts on demand.
- **Read every control's focus ring without tabbing.** In Chromium, a script's `el.focus()` matches `:focus-visible` once there has been any keyboard event. Press Shift first, then focus each control in `page.evaluate` and read `outline-*` and `box-shadow`. `web/e2e/consistency.spec.js` does this. Skip unselected tabs, because focusing one chooses it.
- **`pkill -f boardtest` can kill your own shell.** The pattern also matches the command line of the shell running `pkill`. Stop a test server by the pid that `ss -ltnp` shows for its port.
- **Moving the suites off their ports.** When a stale server holds 7791, run the board suite from a copy of its config with other ports. Both analytics specs hard-code their second server's address, so remap it in a temporary copy of the spec as well as in the config. The board's `web/e2e/analytics.spec.js` uses `127.0.0.1:7789`, and the site's `site/e2e/analytics.spec.js` uses `127.0.0.1:7792`. Run from a moved config, the original spec fails three or four tests on the port alone, so don't count those as regressions.
- **With a mouse, a hovered hand card rises.** A press at the card's resting centre can come up on the board under it. Hover the card and let the rise finish before pressing, as a person would.
- **`main` is the mat scope** (`data-scope="mat"`). A test that wants the interface's colour roles must read them from `document.documentElement`, not from `main`.
- **The timeline's lines scroll.** Box comparisons across themes must leave out everything inside `.timeline`, or smooth scrolling makes them differ run to run.
- **`touchStart` and `touchDrag` scroll their card into view first, and that breaks edge hands.** The landscape mat and the tablet held upright show your hand as a strip cut off at the screen's bottom edge (`overflow-y: hidden`). There, `scrollIntoViewIfNeeded()` scrolls the row up inside its clip, about 44px, and the cards end up standing over the player bar. A drop onto the bar's piles then lands on the hand, which a real finger can't do. Start the finger on the on-screen part of the card instead, as `dragFromEdge` in `web/e2e/layouts.spec.js` does.
- **Each What's new entry moves two site checks.** `site/e2e/whats-new.spec.js` pins the newest entry's title and date. When you add an entry, that test moves to the new one and the previous entry gets its own test, found by its title. The page also grows, so `site/e2e/__screenshots__/{laptop,phone}/docs-whats-new.png` must be re-recorded. No other site baseline should change.
- **`--update-snapshots` alone rewrites only the captures that differ** (Playwright's default `changed` mode). After re-recording one profile on purpose, run the specs again without the flag in every profile, so you can see the others did not move.
