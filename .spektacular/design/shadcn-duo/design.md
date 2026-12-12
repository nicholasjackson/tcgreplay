---
created_date: "2026-12-06"
document_status: draft
specs:
    - 20261206125626-af9039a7-shadcn-board-and-duo-layouts
    - 20261206135504-8c5d0aa4-interface-restyle
    - 20261206135504-7a3fb132-layouts-by-screen-shape
---

# shadcn interface and layouts by screen shape

Two changes to the board, designed together:

1. **The interface is rebuilt from shadcn/ui components**, in the Studio colours and fonts. This covers the header, menus, panels, dialogs, timeline and toasts.
2. **The board picks its layout from the screen's shape and size**, not from whether it is a phone or a tablet. This gives the iPhone Duo a layout for each of its two screens and each way up.

The earlier designs still apply where this one doesn't replace them:
- **mobile-board/design.md** sets interaction: gestures, dragging, target mode, the menu model and its containers.
- **studio/design.md** sets the look: colour roles, mats, themes and fonts.
- **wide-board/design.md** sets the landscape mat.

This design replaces two things in them:
- Studio's styling of individual controls is replaced by the shadcn components below.
- The "Board layout" sections of mobile-board and Studio are replaced by the layout rule below.

Mockups, in `.spektacular/work/` in the tcgreplay repo:
- `shadcn-redesign/before-after.html`: each interface part, today and in shadcn.
- `shadcn-redesign/iphone.html`: the four Duo layouts in shadcn with Studio colours.
- `phone-layouts/mockups.html`: the layouts with card-size working, next to screenshots of today's board.

## shadcn foundation

- The board uses **shadcn-svelte**, the Svelte version of shadcn/ui, on **Tailwind CSS v4**. Components are added with its CLI into `web/src/lib/components/ui/`, one folder per component. They are owned code, and may be edited.
- **The Studio colours, not shadcn's neutral defaults.** shadcn's theme variables are generated from `internal/design/tokens.json` by the same `go generate` step that writes `tokens.css`, so the tokens stay the single source. Nothing hand-copies a colour.

  | shadcn variable | Studio token | Light | Dark |
  |---|---|---|---|
  | `--background` | `bg` | `#F6F7F9` | `#0F1217` |
  | `--card`, `--popover` | `panel`, `panel-raised` | `#FFFFFF` | `#171B22`, `#1D222B` |
  | `--foreground` | `ink` | `#14171C` | `#E6E9EE` |
  | `--muted-foreground` | `muted` | `#5B6370` | `#9AA3B2` |
  | `--primary` / `--primary-foreground` | `primary` / `on-primary` | navy `#13285C` / white | cyan `#5CC8F2` / `#04121F` |
  | `--secondary`, `--muted` | `panel-sunk` | `#F6F7F9` | `#171B22` |
  | `--accent` | `hover` | `#EEF2F7` | dark `hover` |
  | `--border` / `--input` | `line` / `control-line` | `#E2E5EA` / `#D5DAE1` | `#262C36` / `#333A46` |
  | `--destructive` | `danger` | `#B42318` | `#FF8A80` |
  | `--ring` | cyan | `#5CC8F2` | `#5CC8F2` |
  | `--radius` | `radius-s` + 2 | 0.5rem | 0.5rem |

- **Fonts:** IBM Plex Sans for text and IBM Plex Mono for numbers, as Studio sets them.
- **Icons:** Lucide (`@lucide/svelte`), shadcn's icon set. They replace the hand-drawn SVGs and the ☰ and ◎ characters.
- **On the mat**, controls use a dark scope generated from the current mat's colours:

  | shadcn variable | Mat colour |
  |---|---|
  | `--card` | zone |
  | `--secondary` | chip |
  | `--foreground` / `--muted-foreground` | mat text / muted |

  The primary colour on the mat is End turn's `#38BDF8`, in every theme. Switching the mat (slate, felt, navy) or the interface (light, dark) changes token values only, as Studio requires.
- **Touch sizes:** under a coarse pointer, Button, Toggle, Tabs, Select and menu items use a `touch` size of 44px, because shadcn's sizes stop at 40px. With a mouse they keep shadcn's sizes.

## The interface, part by part

| Part | shadcn components | Changes from today |
|---|---|---|
| Header | Breadcrumb, Select (branch), Tabs (Play/Review), Switch (Reveal all), Badge (Live), Button ghost/outline icons, Tooltip | None in behaviour. |
| ☰ menu | DropdownMenu with CheckboxItem, RadioGroup, Label, Separator, Sub | Hide timeline and Move timeline below the board move into a Timeline submenu. |
| Pokémon menu, mouse | ContextMenu; ButtonGroup around an Input for damage; ToggleGroup for conditions; Item for attached cards | Section labels are sentence case. |
| Attack panel | Popover (mouse) or panel content (touch); ButtonGroup; ToggleGroup for ×2 Weakness and −30 Resistance; Item for the target; one full-width Button | None. |
| Pokémon menu, tablet | Dialog with Card/Text Tabs | None. |
| Pokémon menu, phone | Drawer from the bottom, with its swipe handle, over the board's top | It no longer covers the whole screen: the top of the board stays visible. It still closes with ✕, a swipe down or the browser's back. |
| Hand card menu, deck menu, Draw N, Look at top N | The same parts as the Pokémon menu | None. |
| Target mode banner | Alert with a Cancel Button | None. |
| Pile view | Dialog, a count Badge in the title, an Item per card, its actions as icon Buttons in a ButtonGroup | The key strip goes. With a mouse, each action button has a Tooltip. On touch screens the buttons show their names. |
| Timeline | Sidebar (inset), ButtonGroup for playback, Select for speed, Slider for the scrubber, ScrollArea, Badge on turn headings, extra-small ghost icon Buttons for ▶ and ↺ | None. |
| Warnings pill and list | Badge and Popover | None. |
| Toasts (errors, warnings, the prize reminder) | Sonner, as shadcn-svelte ships it | Toasts can carry an action. The prize reminder offers Take prize. |
| On the mat: counters, coin, Draw, End turn, turn tag, damage, conditions, HP bar | Button outline (counters), Button secondary (coin, Draw), Button primary (End turn), Badge (turn, damage, conditions), Progress (HP) | None. |
| Bench, Active panels, turn strip | Card styling: a faint panel with a hairline border; Active panels keep a ring in the player's colour; empty Bench spaces are dashed outlines | None. |

The cards themselves, Energy dots, prize pips and the mat surface stay the board's own: shadcn has nothing for them.

The menu model, its renderer and the three containers stay as mobile-board describes them. The renderer draws them with these components instead of its own markup.

## Layouts by screen shape

The board picks a layout from the board area's size, its shape and the pointer, and checks again whenever any of these changes: rotating, folding or unfolding, resizing, showing or hiding Safari's toolbars, or moving the timeline. Card sizes are worked out from the board area, as today.

| Pointer | Shape and size | Layout | Example screens |
|---|---|---|---|
| Touch | Portrait, narrower than 640px | **Phone, upright** (layout A) | Duo folded 466×678; iPhone 393×659 |
| Touch | Portrait, narrower than 640px, and A's Bench cards would fall below 44px | **Phone, upright, compact** | Duo folded with Safari's toolbars, about 466×490; iPhone SE in Safari 375×548 |
| Touch | Landscape, 400–639px tall | **Phone, sideways** (layout B) | Duo folded 678×466 or 678×410 |
| Touch | Landscape, under 400px tall | The "turn your phone upright" notice, as today | iPhone 852×340 |
| Touch | Portrait, 640px or wider | **Tablet, upright** | Duo open 669×951; iPad mini 744×1133 |
| Touch | Landscape, 640px or taller | **The landscape mat** (wide-board design) | Duo open 951×669; iPad 1180×820 |
| Mouse | Any | Unchanged: the desktop mat, or the landscape mat when the board area is 1600px wide or more | |

The iPhone Duo's sizes come from developers measuring the Xcode simulator; Apple hasn't published them. The rule doesn't name devices, so a different measurement only changes which row a screen falls in.

### Phone, upright (layout A)

From top to bottom:
1. The opponent's counter bar, which holds the connection dot and ☰.
2. The opponent's Bench.
3. Both Active Pokémon in one row: yours first, then the opponent's.
4. The turn strip: the Stadium, the turn, the coin and End turn.
5. Your Bench.
6. Your counter bar.
7. Your hand, a row that scrolls sideways with a "+n" hint.

- **Card size:** from the height left, up to what five Bench cards across the width allow. Today's 56px cap goes. The Active cards are a little larger than the Bench.
- **What moves behind ☰:** the game name, branch, Play/Review, Reveal all and the timeline, as today.

### Phone, upright, compact

Layout A with one row fewer:
- the Stadium sits between the two Active Pokémon;
- the turn tag moves to the opponent's counter bar;
- the coin and End turn join the right of your counter bar.

### Phone, sideways (layout B)

Four card rows down the middle (the opponent's Bench, the Active Pokémon, your Bench, your hand), with a column on each side:
- **Left column:** the opponent's counters at the top, yours at the bottom, each as a two-across grid with Prizes.
- **Middle row:** the Stadium, then your Active, then the opponent's.
- **Right column:** ☰ at the top; the turn, Coin and End turn at the bottom.
- **The opponent's hand** is a count.
- **Notches and the Dynamic Island:** the board keeps clear of the side they're on, using the safe-area insets.

### Tablet, upright

From top to bottom:
1. The opponent's hand, hanging off the top edge.
2. The opponent's player bar: name, prize pips and count, then Hand, Deck, Discard and Lost buttons and the top of the discard pile.
3. The opponent's Bench.
4. Both Active Pokémon in one row, yours first, each captioned with whose it is.
5. The turn strip: the Stadium at 0.6 of a card's width, its name, the turn, Coin, Draw and End turn.
6. Your Bench.
7. Your player bar.
8. Your hand, hanging off the bottom edge with about two thirds of each card showing.

- **Card size:** set by five Bench cards across the width, or by the height when that is smaller. That is 93px on the Duo open, 78px with Safari's toolbars and 118px on an iPad mini.
- **The header** stays on one row: the mark, game name, branch, Play/Review, the connection dot, the timeline button and ☰. Reveal all moves into ☰.

### The landscape mat on touch tablets

The wide-board design's landscape mat, unchanged, in its new place: every touch screen held sideways that is 640px or taller. Cards are 78px on the Duo open and 98px on a landscape iPad, against 44–67px on today's mat.

### The timeline on tablets

On touch tablets, either way up, the timeline is a sheet that slides in from the right over the board, from the header's timeline button. It doesn't take a column beside the board. It closes with its ✕, by tapping the board, or with the timeline button.

Phones keep the timeline as a full-screen sheet opened from ☰. The mouse layouts keep the timeline beside or below the board, as today.

## Tests

- **Playwright tests** that find elements by the board's own class names (`.sheet`, `.chip`, `.btn`) change to roles and labels wherever possible.
- **Colour checks** (`menus.spec.js` and similar) check the shadcn variables generated from the tokens.
- **New tests** in Chromium's touch emulation cover:
  - each row of the layout table, by viewport size and pointer, including folding (466×678 to 669×951) and Safari's toolbars appearing (466×678 to 466×490);
  - the tablet timeline sheet;
  - the phone menu drawer.

## Not part of this design

- **The website** (`site/`). It keeps its own markup and the shared tokens.
- **Changes to the mouse layouts**, apart from the restyle.
- **A sideways layout for phones under 400px tall.** They keep the "turn upright" notice.
- **New board actions, rules or gestures.**
