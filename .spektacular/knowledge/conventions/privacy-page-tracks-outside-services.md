---
tags: [privacy, site, webui, fonts, retention, terms]
---

# Update the privacy page with any new outside resource or remembered setting

The privacy page (`site/src/pages/privacy.astro`) makes promises that ordinary feature work can quietly break:

- **The only thing the website loads from another site is Cloudflare's visitor-counting script.** Adding any outside resource makes that untrue: web fonts (Google Fonts, for example), a CDN script or stylesheet, an embed, or remote images beyond the card images.
- **It names the display settings the board remembers in the browser** (replay speed, autoplay, where the panel sits, prize reminders). A new setting, such as a theme choice, must be added to that list.
- **It says what the playmat stores and for how long** (saved games, import reports, sign-ins), each retention figure marked `data-retention="<kind>"` and checked by `site/e2e/privacy.spec.js` against the Retention table in `docs/observability.md`. A new kind of stored data needs its own section, a retention figure in both places, and the kind added to the spec's list.

Rule: a change that adds an outside resource to the board or the website, a new browser-remembered setting, or anything newly stored about a player must update the privacy page in the same change. **The terms page (`site/src/pages/terms.astro`, "Your games") also describes what happens to games**, so a change to what is stored updates it too. The page's cookie wording must still say whose cookies they are (see the `__cf_bm` gotcha).

Surfaced while specifying the Studio redesign. IBM Plex loads from Google Fonts and the board gains interface and mat theme settings, and the privacy page promised neither. Saved games (2026-11-28) showed the storage promises live on the terms page as well.
