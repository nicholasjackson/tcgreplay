import { toast as sonner } from 'svelte-sonner';
import { chooseLayout } from './layout.js';

// Shared reactive UI state. The server is authoritative: everything here is
// either a copy of what it pushed or purely local presentation state.
export const app = $state({
  connected: false,
  // Signed-in account's email on the hosted playmat; null on the desktop.
  account: null,
  // How the account signed in: 'google', or 'password' for a reviewer or
  // invited account.
  accountProvider: 'google',
  // Set while a sign-out is on its way, so the closing live connection
  // does not send the user straight back through sign-in.
  signingOut: false,
  human: 'p1',
  claude: 'p2',
  // Name of the assistant playing the claude seat over MCP (Claude, Codex, Gemini).
  assistant: 'Assistant',
  reveal: false,
  // Why there is no game, when the server says (an expired game); '' otherwise.
  notice: '',
  // What the assistant is doing: 'waiting' for the human's turn, 'acting'
  // (its own turn: the board is locked), 'deciding' (it answers a decision;
  // the human keeps playing what does not depend on it), 'stopped'
  // responding, or ''.
  opponent: '',
  // The decision it is making ('promote' or 'answer_card') while deciding,
  // or the one it left unanswered when it stopped; '' otherwise.
  decision: '',
  // Latest snapshot from the server (game, branch, mode, board, log, ...).
  snap: null,
  // Board being displayed; differs from snap.board while animating frames.
  board: null,
  // Card definitions by TCGdex id, fetched lazily.
  cards: {},
  highlight: [],
  caption: '',
  panelOpen: true,
  // Where the timeline sits: 'side' (right of the board) or 'bottom'
  // (below it, for tall screens). Remembered in this browser.
  panelAt: 'side',
  // The docked timeline's height in pixels, once its handle has been
  // dragged; null for the layout's own. Kept for this page only: the
  // settings this browser remembers are listed on the privacy page.
  dockHeight: null,
  // The open action sheet: build() returns the menu model (see
  // actions.js), re-run as the board changes; pointerType picks its
  // container and x, y place the desktop popover.
  sheet: null, // {build, pointerType, x, y}
  // An action waiting for its destination to be tapped (lib/target.js).
  target: null, // {prompt, hint, card, candidates, run}
  // shape is the board's layout, chosen from the screen by the layout rule
  // (lib/layout.js): 'phone-upright', 'phone-compact', 'phone-sideways',
  // 'notice' (turn your phone upright), 'tablet-upright', 'landscape' (the
  // landscape mat) or 'mat' (today's desktop mat). App measures the screen
  // and feeds the rule (setScreen).
  shape: 'mat',
  // layout is the kind of screen: 'phone' (the phone layouts and the
  // notice), 'tablet' (any other touch screen) or 'desktop' (a mouse,
  // 640px wide or more). The card-menu containers, views and timeline
  // follow it.
  layout: 'desktop',
  // wide is true when the board is the landscape mat (wide-board design):
  // on a touch screen held sideways 640px or taller, or with a mouse when
  // the board area (beside or above the timeline) is 1600px wide or more.
  wide: false,
  modal: null, // {kind, ...}
  zoom: null, // card view
  dragging: null,
  // Playback (see playback.svelte.js): viewHead is the event the board
  // shows; held marks moves by Claude not yet played; replay is a replay
  // in progress.
  viewHead: 0,
  held: null,
  replay: null,
  replaySpeed: 1,
  // Play the assistant's moves on the board as they arrive, rather than
  // holding them for the playback bar. Remembered in this browser.
  autoplay: true,
  // Show "Knocked Out: take N prize cards" after a knock-out. Off for
  // practising without the hint. Remembered in this browser.
  prizeReminders: true,
  // The interface theme ('light' or 'dark') and the mat ('slate', 'felt'
  // or 'navy'), applied as data-theme and data-mat on the document root.
  // Remembered in this browser; index.html applies them before first paint.
  theme: 'light',
  mat: 'slate',
  acting: false, // a request of the viewer's own is in flight
  deckListShow: 'all', // deck list filter: all, unplayed or undrawn
  lastLog: 0, // highest log id seen, to mark new lines
});

export const THEMES = ['light', 'dark'];
export const MATS = ['slate', 'felt', 'navy'];

try {
  if (localStorage.getItem('panelAt') === 'bottom') app.panelAt = 'bottom';
  if (localStorage.getItem('prizeReminders') === 'off') app.prizeReminders = false;
  if (THEMES.includes(localStorage.getItem('theme'))) app.theme = localStorage.getItem('theme');
  if (MATS.includes(localStorage.getItem('mat'))) app.mat = localStorage.getItem('mat');
} catch {
  // storage unavailable: keep the default
}

// screen is what the layout rule reads: whether the pointer is coarse, the
// screen area's width and height (the app's box less the safe-area
// insets), and the board area's width (with a mouse). It starts from the
// window, so the first paint has the right layout; App measures the rest.
const coarse = matchMedia('(pointer: coarse)');
const screen = { touch: coarse.matches, width: innerWidth, height: innerHeight, boardW: 0 };

// setScreen takes any of the rule's inputs that changed, re-runs the rule
// and writes the result, each value only when it changed, so a resize
// re-renders the board only when its layout does.
export function setScreen(next) {
  Object.assign(screen, next);
  const { shape, layout, wide } = chooseLayout(screen);
  if (app.shape !== shape) app.shape = shape;
  if (app.layout !== layout) app.layout = layout;
  if (app.wide !== wide) app.wide = wide;
}
coarse.addEventListener('change', () => setScreen({ touch: coarse.matches }));
setScreen({});

// lastPointer is the kind of pointer that last went down, and when. A
// click's own pointerType can't be trusted: iOS Safari reports a tap's
// click as "mouse", and older browsers report nothing.
let lastPointer = { type: 'mouse', at: 0 };
addEventListener('pointerdown', (ev) => (lastPointer = { type: ev.pointerType, at: ev.timeStamp }), { capture: true });

// pointerTypeOf is the kind of pointer behind an event (mouse, pen or
// touch): the pointer that just went down, else what the event says.
export function pointerTypeOf(ev) {
  if (ev.timeStamp - lastPointer.at < 1500) return lastPointer.type;
  return ev.pointerType || 'mouse';
}

// openSheet opens a card's actions from the event that asked for them: a
// tap gets the phone sheet or tablet panel, a mouse the popover.
export function openSheet(ev, build, pointerType = pointerTypeOf(ev)) {
  app.sheet = { build, pointerType, x: ev.clientX, y: ev.clientY };
}

// setPrizeReminders turns the knock-out prize reminder on or off.
export function setPrizeReminders(on) {
  app.prizeReminders = on;
  try {
    localStorage.setItem('prizeReminders', on ? 'on' : 'off');
  } catch {
    // storage unavailable: the choice lasts for this page only
  }
}

// setTheme switches the interface between light and dark.
export function setTheme(theme) {
  if (!THEMES.includes(theme)) return;
  app.theme = theme;
  document.documentElement.dataset.theme = theme;
  try {
    localStorage.setItem('theme', theme);
  } catch {
    // storage unavailable: the choice lasts for this page only
  }
}

// setMat switches the mat between slate, felt and navy.
export function setMat(mat) {
  if (!MATS.includes(mat)) return;
  app.mat = mat;
  document.documentElement.dataset.mat = mat;
  try {
    localStorage.setItem('mat', mat);
  } catch {
    // storage unavailable: the choice lasts for this page only
  }
}

// setPanelAt moves the timeline to the side or the bottom.
export function setPanelAt(at) {
  app.panelAt = at;
  try {
    localStorage.setItem('panelAt', at);
  } catch {
    // storage unavailable: the choice lasts for this page only
  }
}

// toast shows a transient message as one of the design's toasts: kind is
// error, warn or info, each staying as long as before. action, when given
// ({ label, run }), is a button on the toast; a toast without one lets a
// tap through to the board under it (app.css).
export function toast(text, kind = 'info', action) {
  const opts = {
    duration: { error: 7000, warn: 5500, info: 3500 }[kind] ?? 3500,
    action: action && { label: action.label, onClick: action.run },
    class: action ? 'has-action' : '',
  };
  if (kind === 'error') sonner.error(text, opts);
  else if (kind === 'warn') sonner.warning(text, opts);
  else sonner(text, opts);
}

const requested = new Set();

// cardInfo returns a card definition, fetching it on first use.
export function cardInfo(def) {
  if (!def) return null;
  if (app.cards[def]) return app.cards[def];
  if (!requested.has(def)) {
    requested.add(def);
    // no-cache also skips responses cached under an older max-age.
    fetch(`/api/card?def=${encodeURIComponent(def)}`, { cache: 'no-cache' })
      .then((r) => (r.ok ? r.json() : null))
      .then((c) => {
        if (c) app.cards[def] = c;
      })
      .catch(() => {});
  }
  return null;
}

// benchSlots is a side's bench as the board shows it. A Stadium such as
// Area Zero Underdepths lets a bench hold 8: once the shown slots are full,
// it offers the next one to drop on.
export function benchSlots(side) {
  const expands = /\b8 Pokémon on (their|his or her) Bench/.test(cardInfo(app.board?.stadium?.def)?.effect ?? '');
  return expands && side.bench.length < 8 && side.bench.every(Boolean) ? [...side.bench, null] : side.bench;
}

// A card image is tried in stages, one per candidate address, in the
// order info.images lists its sources. A base-path entry gives its address
// with the size file appended (with ?v=<image_version> when the server
// gives a copy's content version, so changed art gets a new address past
// browser and CDN caches), then its image_fallback with the size file (the
// card source, when the address is a CDN copy). A file entry
// (image_file) gives its address as is, for every size. When an image
// fails to load the board moves to the next stage; past the last one
// nothing is left to load, so it shows its text stand-in or Energy token.
// Each image spot keeps its own stage and resets it to 0 when it shows
// another card.

// imageCandidates lists the addresses to try for info's image at size
// (low.webp or high.webp), in order.
export function imageCandidates(info, size) {
  const out = [];
  for (const img of info?.images ?? []) {
    if (!img?.image) continue;
    if (img.image_file) {
      out.push(img.image);
      continue;
    }
    const v = img.image_version ? `?v=${encodeURIComponent(img.image_version)}` : '';
    out.push(`${img.image}/${size}${v}`);
    if (img.image_fallback) out.push(`${img.image_fallback}/${size}`);
  }
  return out;
}

// imageSrc is the address of the image file at size for info at stage, or
// null when the stage has nothing to load.
export function imageSrc(info, size, stage) {
  return imageCandidates(info, size)[stage] ?? null;
}

// nextImageStage is the stage after the image at stage failed to load.
// Every size has the same number of candidates, so the stage counts the
// same for the mat, the zoom and the preview.
export function nextImageStage(info, stage) {
  return stage + 1;
}

// ownerOf returns the seat that owns a card from its iid ("p1-12" -> p1).
export function ownerOf(iid) {
  return String(iid).split('-')[0];
}

// oppActing reports whether the assistant is acting, so the server refuses
// the human's game actions until it finishes.
export function oppActing() {
  return app.opponent === 'acting';
}

// isMyTurn reports whether the human may act now.
export function canAct() {
  const b = app.snap?.board;
  if (!b || oppActing()) return false;
  if (app.snap.mode === 'review') return true;
  return b.phase === 'setup' || (b.turn_open && b.current === app.human);
}
