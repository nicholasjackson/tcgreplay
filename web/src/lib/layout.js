// The board's layout rule (design shadcn-duo, "Layouts by screen shape"):
// which board a screen gets, from whether its pointer is touch or a mouse,
// the size and shape of the screen area, and with a mouse the board
// area's width. It is a pure function of those, with no DOM, so the same
// screen always gets the same board. App.svelte measures and feeds it
// (store.svelte.js setScreen); the rest of the board reads its results.

// PHONE_A holds the constants of layout A's card size (phone upright):
// a benched card is as wide as the height left over allows, up to five
// across the width. rest is the height of everything that is not a card
// (counter bars, strip, readouts, the least gaps), k how many card widths
// the card rows take (two Benches, the Actives' row and the hand), wrest
// the width beside five Bench cards (their zone's padding and gaps and
// the row's margins). App writes them onto .app as --a-rest, --a-k and
// --a-wrest, and layout A's --cw reads them, so the compact decision
// below and the drawn board agree.
//
// Measured on the built board (2026-12-07): the fixed parts are the two
// counter bars (44px each, the header sharing the first), the strip
// (61.5px: a fingertip-wide Stadium thumbnail), each Bench's zone padding,
// readout and its gap (33px each), the Actives' panel padding (16px), the
// six least gaps between the seven rows (4px each) and the 10px foot:
// 265.5px. 268px leaves room for the Actives' readout, which is a little
// taller than their cards at the smallest sizes (a 44px Bench). The card
// rows are two Bench cards (88/63 of a width each) and the Actives' row
// and the hand at 1.07 widths each: 5.784 card widths. Across, five Bench
// cards sit beside 72px: the rows' 12px margins, the zone's 8px padding
// and four 8px gaps. So the Duo folded (466×678) gets 70.9px cards, and
// with Safari's toolbars (466×490) 38.7px, which makes it compact.
export const PHONE_A = { rest: 268, k: 5.784, wrest: 72 };

// PHONE_COMPACT holds the compact form's: layout A with one row fewer.
// The strip's row goes (the Stadium moves between the Actives, the turn
// tag beside ☰, Coin and End turn beside your counters), so rest loses
// the strip's 61.5px and one 4px gap; the card rows and the width are
// layout A's. App writes them onto .app as --c-rest and --c-k.
export const PHONE_COMPACT = { rest: 203, k: 5.784 };

// PHONE_B holds layout B's (phone sideways): four card rows down the middle
// (the opponent's Bench, the Stadium and both Actives, your Bench, your
// hand), each card row one card tall, so k is four cards' heights (88/63
// of a width each). rest is the height of the rest: the two Benches'
// zone padding and readouts, the Actives' panel padding, the least gaps
// and the foot. cols is the width beside five Bench cards: the counters'
// and controls' columns, the Bench zone's padding and gaps and the rows'
// margins. App writes them as --b-rest, --b-k and --b-cols.
//
// Measured on the built board (2026-12-08): each Bench row is its cards
// and 21px (a 14px readout, its 3px gap and the zone's 2px padding above
// and below), the Actives' row its card and 8px of panel padding, the
// hand its cards alone; with three 2px gaps and a 2px foot that is 58px,
// so 60 leaves 2px. The Duo folded sideways (678×466) gets
// 72.6px Bench cards, 678×410 62.6px. Across, the counters' column is
// 108px, the controls' about 100px, and five Bench cards sit beside 48px
// of gaps, padding and margins: 256px, so 260.
export const PHONE_B = { rest: 60, k: 5.588, cols: 260 };

// TABLET_UP holds the tablet held upright's: a benched card is as wide as
// five Bench cards across the width allow (across card widths: five
// cards, four 0.11 gaps and the zone's padding, beside wrest of margins),
// or the height left over when that is smaller. rest is the height of
// everything that is not a card, k how many card widths the card rows
// take. App writes them as --t-rest, --t-k, --t-wrest and --t-across.
//
// Measured on the built board (2026-12-08): the fixed parts are the two
// player bars (44px each), the opponent's peeking hand (44px), the five
// 8px gaps between the six rows, the hands' 4px from the bars, each
// Bench's readout and its gap (about 18px each), the Actives' captions
// and panel padding (28px) and the strip's padding (16px): about 258px,
// so 264 leaves a little. The card rows are two Bench cards (88/63 of a
// width each) with their zones' 0.1 of a width of padding, the Actives at
// 1.1 widths, the strip's Stadium at 0.6 and two thirds of your hand's
// card: 6.31 card widths. Across, five Bench cards, four 0.11 gaps and the
// zone's padding are 5.6 widths, beside the bars' 12px margins. So the
// Duo open (669×951) gets about 95px cards, with Safari's toolbars
// (669×855) 80px, and an iPad mini (744×1133) 124px.
export const TABLET_UP = { rest: 264, k: 6.31, wrest: 24, across: 5.6 };

// phoneCard is layout A's Bench card width for a screen area, before any
// fit correction and with no cap. The compact form is chosen from this,
// never from the fitted card size: compact gives bigger cards, so deciding
// from those would flip the board back and forth.
export function phoneCard(width, height) {
  return Math.min((width - PHONE_A.wrest) / 5, (height - PHONE_A.rest) / PHONE_A.k);
}

// phoneShape is phone upright, or its compact form when layout A's Bench
// cards would fall under a fingertip's 44px.
function phoneShape(width, height) {
  return phoneCard(width, height) < 44 ? 'phone-compact' : 'phone-upright';
}

// shapeOf picks the layout, row by row of the design's table.
function shapeOf({ touch, width, height, boardW }) {
  if (!touch) {
    // A mouse window under 640px wide gets the phone board (the user's
    // decision, 2026-12-06); wider ones today's desktop mat, or the
    // landscape mat once the board area is 1600px wide or more.
    if (width < 640) return phoneShape(width, height);
    return boardW >= 1600 ? 'landscape' : 'mat';
  }
  if (height >= width) {
    // Upright, under 640px wide: the Duo folded 466×678, an iPhone
    // 393×659; compact with Safari's toolbars, 466×490 or an iPhone SE's
    // 375×548.
    if (width < 640) return phoneShape(width, height);
    // Upright, 640px wide or more: the Duo open 669×951, an iPad mini
    // 744×1133.
    return 'tablet-upright';
  }
  // Sideways, under 400px tall: an iPhone's 852×340 gets the notice.
  if (height < 400) return 'notice';
  // Sideways, 400–639px tall: the Duo folded 678×466 or 678×410.
  if (height < 640) return 'phone-sideways';
  // Sideways, 640px tall or more: the Duo open 951×669, an iPad 1180×820.
  return 'landscape';
}

// chooseLayout returns the layout (shape) and the two summaries the rest
// of the board reads: layout, the kind of screen ('phone', 'tablet' or
// 'desktop', its meaning before this rule), and wide, the board is the
// landscape mat.
export function chooseLayout(screen) {
  const shape = shapeOf(screen);
  const phone = shape.startsWith('phone') || shape === 'notice';
  const layout = phone ? 'phone' : screen.touch ? 'tablet' : 'desktop';
  return { shape, layout, wide: shape === 'landscape' };
}
