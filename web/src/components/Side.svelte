<script>
  // One player's half of the mat. The opponent's half is mirrored: the
  // player block, bench and discard on the outside, the Active panel
  // towards the middle. On the landscape mat
  // (app.wide) a half is one row of prizes, bench and piles, and the Strip
  // holds both Active Spots.
  import { app, benchSlots, openSheet } from '../lib/store.svelte.js';
  import { deckMenu, dropOnZone, tuckedOf, TUCK_CAP } from '../lib/actions.js';
  import { dropZone } from '../lib/pointer.svelte.js';
  import { act } from '../lib/ws.js';
  import Card from './Card.svelte';
  import Stack from './Stack.svelte';
  import CounterBar from './CounterBar.svelte';
  import PlayerBar from './PlayerBar.svelte';
  import { Button } from '$lib/components/ui/button/index.js';

  // status is the opponent's status badge ("Opponent is waiting"), if any.
  let { seat, mirrored = false, name = seat, status = '' } = $props();

  const side = $derived(app.board.sides[seat]);
  const mine = $derived(seat === app.human || app.snap?.mode === 'review');
  const slots = $derived(benchSlots(side));
  // Phone sideways (layout B): the opponent's counters run down the left
  // column, so a card menu's drawer starts under the opponent's Bench.
  const sideways = $derived(app.shape === 'phone-sideways');
  // A tablet held upright: a player bar and the Bench, the Strip holding
  // both Actives (as on the landscape mat).
  const upright = $derived(app.shape === 'tablet-upright');
  // tucks is the most tucked strips (Tools, Special Energy) any benched
  // Pokémon shows: every slot on the Bench leaves that much room above its
  // card, so the row's cards stay level. The phone draws none.
  const tucks = $derived(app.layout === 'phone' ? 0 : Math.max(0, ...slots.map((b) => Math.min(TUCK_CAP, tuckedOf(b).length))));
  // pile makes a deck, discard or Lost Zone pile a drop zone.
  const pile = (zone) => dropZone(zone, (data) => dropOnZone(data, zone));
  function prize(p) {
    if (!p.card) return;
    if (!mine) return;
    const args = { slot: p.slot };
    if (seat !== app.human) args.seat = seat;
    act('take_prize', args);
  }
  function openPile(zone) {
    app.modal = { kind: 'pile', seat, zone };
  }
  function deck(ev, pointerType) {
    openSheet(ev, () => deckMenu(seat), pointerType);
  }
  const topOf = (pile) => (pile && pile.length ? pile[pile.length - 1] : null);
  // pips are today's mat's six prize pips: the prizes still to take first,
  // each tapped to take that prize as its card once was, then the taken.
  const pips = $derived([...side.prizes.filter((p) => p.card), ...side.prizes.filter((p) => !p.card)]);
  const openPrizes = () => (app.modal = { kind: 'prizes', seat });
  const openHand = () => (app.modal = { kind: 'hand', seat });

  // offscreen counts the bench slots past the right edge of the phone's
  // scrolling bench row, for its "+n ›" hint.
  let hidden = $state(0);
  function offscreen(row) {
    const update = () => {
      const edge = row.getBoundingClientRect().right;
      hidden = [...row.children].filter((c) => c.getBoundingClientRect().left >= edge - 4).length;
    };
    const ro = new ResizeObserver(update);
    ro.observe(row);
    // A slot added or taken away changes the count without resizing the row.
    const mo = new MutationObserver(update);
    mo.observe(row, { childList: true });
    row.addEventListener('scroll', update, { passive: true });
    update();
    return () => {
      ro.disconnect();
      mo.disconnect();
      row.removeEventListener('scroll', update);
    };
  }
</script>

<!-- The landscape mat's Deck, Discard and Lost Zone: recessed boxes in a
     row at the end of its player row. -->
{#snippet piles()}
  <div class="piles">
    <div
      class="pile deck"
      {@attach pile('deck')}
      onclick={deck}
      oncontextmenu={(ev) => { ev.preventDefault(); deck(ev, 'mouse'); }}
      role="button"
      tabindex="0"
      onkeydown={(ev) => ev.key === 'Enter' && deck(ev)}
    >
      {#if side.deck_count}
        <Card card={{ iid: 'deck', hidden: true }} draggable={false} onclick={deck} />
      {/if}
      <span class="label">Deck <b>{side.deck_count}</b></span>
    </div>
    <div
      class="pile"
      {@attach pile('discard')}
      role="button"
      tabindex="0"
      onclick={() => openPile('discard')}
      onkeydown={(ev) => ev.key === 'Enter' && openPile('discard')}
    >
      {#if topOf(side.discard)}
        <Card card={topOf(side.discard)} from="{seat}:discard" onclick={() => openPile('discard')} />
      {/if}
      <span class="label">Discard <b>{side.discard.length}</b></span>
    </div>
    <div
      class="pile lost"
      {@attach pile('lost')}
      role="button"
      tabindex="0"
      onclick={() => openPile('lost')}
      onkeydown={(ev) => ev.key === 'Enter' && openPile('lost')}
    >
      {#if topOf(side.lost)}
        <Card card={topOf(side.lost)} size="sm" from="{seat}:lost" onclick={() => openPile('lost')} />
      {/if}
      <span class="label">Lost <b>{side.lost?.length ?? 0}</b></span>
    </div>
  </div>
{/snippet}

{#snippet prizeRow()}
  <!-- Six pips, filled for the prizes still to take: with a mouse,
       clicking one takes that prize, as clicking its card did; the count
       opens the prize cards. On a touch screen six pips are too narrow
       to tap one reliably (and which prize matters once they are
       revealed), so the row is one fingertip-sized button that opens
       the prize cards, each a full card to tap. -->
  <div class="prizes" role="group" title="{side.prizes_left} prizes left" aria-label="Prizes: {side.prizes_left} left">
    <span class="what">Prizes</span>
    {#if app.layout === 'tablet'}
      <Button variant="ghost" class="pips" aria-label="Open the prizes: {side.prizes_left} left" onclick={openPrizes}>
        {#each pips as p (p.slot)}<span class="pip"><span class="prize" class:taken={!p.card}></span></span>{/each}
      </Button>
    {:else}
      <span class="pips">
        {#each pips as p (p.slot)}<button class="pip" disabled={!p.card || !mine} aria-label={p.card ? `Take prize ${p.slot + 1}` : `Prize ${p.slot + 1} taken`} onclick={() => prize(p)}><span class="prize" class:taken={!p.card}></span></button>{/each}
      </span>
    {/if}
    <Button variant="ghost" size="sm" class="count font-mono" aria-label="Open the prizes: {side.prizes_left} left" onclick={openPrizes}>{side.prizes_left}<span class="unit">{' prizes'}</span></Button>
  </div>
{/snippet}

{#if app.layout === 'phone'}
  <!-- The phone board: counters for the piles and prizes, a Bench row
       that scrolls sideways, and the Active panel. -->
  <section class="side phone" class:mirrored aria-label="{seat} side">
    <CounterBar {seat} {name} edge={mirrored && !sideways} />
    <div class="bench-wrap" data-drawer-edge={(mirrored && sideways) || undefined}>
      <div class="row bench zone" data-scroll-x {@attach offscreen}>
        {#each slots as b, i (i)}
          <Stack {seat} slot="bench:{i}" stack={b} label="{seat} bench {i + 1}" />
        {/each}
      </div>
      {#if hidden}<span class="more" aria-hidden="true">+{hidden} ›</span>{/if}
    </div>
    <div class="row active-row">
      <Stack {seat} slot="active" stack={side.active} label="{seat} Active" />
    </div>
  </section>
{:else if upright}
  <!-- A tablet held upright: the player bar and the Bench are rows of the
       board's grid (App.svelte), the opponent's bar above their Bench and
       yours below; both Actives are in the Strip. -->
  <section class="side upright" class:mirrored aria-label="{seat} side">
    <PlayerBar {seat} {name} {mirrored} {status} />
    <div class="row bench zone">
      {#each slots as b, i (i)}
        <Stack {seat} slot="bench:{i}" stack={b} label="{seat} bench {i + 1}" reserve={tucks} />
      {/each}
    </div>
  </section>
{:else if app.wide}
  <!-- The landscape mat: one row of the prize pips, the bench and the
       piles; the opponent's row runs the other way, as across a table. The
       prizes are today's mat's row of pips and a count. -->
  <section class="side wide" class:mirrored aria-label="{seat} side">
    {@render prizeRow()}
    <div class="row bench zone">
      {#each slots as b, i (i)}
        <Stack {seat} slot="bench:{i}" stack={b} label="{seat} bench {i + 1}" reserve={tucks} />
      {/each}
    </div>
    {@render piles()}
  </section>
{:else}
<!-- Today's mat: the Active panel towards the middle, then a row of the
     player block (name, prize pips, pile chips), the bench and the top of
     the discard pile; the opponent's half mirrored. -->
<section class="side mat" class:mirrored aria-label="{seat} side">
  <div class="field">
  <div class="row active-row">
    <Stack {seat} slot="active" stack={side.active} label="{seat} Active" />
  </div>

  <div class="seat-row">
    <div class="block">
      <!-- The name line: the opponent's dot, name and status ("Bob
           waiting"); yours "you", your name and dot. -->
      <div class="seat-name">
        {#if mirrored}<span class="seat-dot" aria-hidden="true"></span><strong>{name}</strong>{#if status}<span class="status {app.opponent}">{status}</span>{/if}{:else}<span class="you">you</span><strong>{name}</strong><span class="seat-dot" aria-hidden="true"></span>{/if}
      </div>
      {@render prizeRow()}
      <!-- Pile buttons: the opponent's hand (it opens the hand view), then
           the deck, the discard and the Lost Zone, each with its count; each
           pile takes a dropped card (the attachments pass through Button's
           rest props onto its <button>). Your hand is on the mat. The pile
           and label classes are what the specs' pile() finds on either mat. -->
      <div class="piles">
        {#if mirrored}
          <Button variant="outline" size="sm" class="chip hand-chip" onclick={openHand} aria-label="Hand {side.hand_count}"><span class="label">Hand <b>{side.hand_count}</b></span></Button>
        {/if}
        <Button
          variant="outline"
          size="sm"
          class="chip pile deck"
          {@attach pile('deck')}
          onclick={deck}
          oncontextmenu={(ev) => { ev.preventDefault(); deck(ev, 'mouse'); }}
        ><span class="label">Deck <b>{side.deck_count}</b></span></Button>
        <Button variant="outline" size="sm" class="chip pile discard" {@attach pile('discard')} onclick={() => openPile('discard')}><span class="label">Discard <b>{side.discard.length}</b></span></Button>
        <Button variant="outline" size="sm" class="chip pile lost" {@attach pile('lost')} onclick={() => openPile('lost')}><span class="label">Lost <b>{side.lost?.length ?? 0}</b></span></Button>
      </div>
    </div>

    <div class="row bench zone">
      {#each slots as b, i (i)}
        <Stack {seat} slot="bench:{i}" stack={b} label="{seat} bench {i + 1}" reserve={tucks} />
      {/each}
    </div>

    <!-- The top of the discard pile: its card and name. It opens the
         pile, takes a dropped card, and its card drags off. -->
    <div
      class="discard-top"
      {@attach pile('discard')}
      role="button"
      tabindex="0"
      onclick={() => openPile('discard')}
      onkeydown={(ev) => ev.key === 'Enter' && openPile('discard')}
    >
      {#if topOf(side.discard)}
        <Card card={topOf(side.discard)} size="sm" from="{seat}:discard" onclick={() => openPile('discard')} />
      {:else}
        <span class="slot-box" aria-hidden="true"></span>
      {/if}
      <span class="caption">
        <span class="what">Top of discard</span>
        <strong>{topOf(side.discard)?.name || 'Empty'}</strong>
      </span>
    </div>
  </div>
  </div>
</section>
{/if}

<style>
  .row { display: flex; gap: calc(var(--cw) * 0.11); justify-content: center; }
  /* A zone: the panel a bench sits on, a card in the mat scope (the mat
     zone) with its hairline border. The hairline is an inset shadow, so
     it adds nothing to the box (the board never scrolls). */
  .zone { background: var(--ui-card); border-radius: var(--radius-m); box-shadow: inset 0 0 0 1px var(--ui-border); }

  /* Today's mat: the Active row, then the player row of the block, the
     bench and the discard, spread to the mat's edges. */
  /* Today's mat: the half's two rows (the Active, and the player block,
     bench and discard) are rows of the mat itself, so the mat spreads all
     six of its rows evenly (App.svelte): the section and its field take no
     box of their own. Each row's order puts the opponent's half the other
     way up: their block row at the top, their Active towards the middle. */
  .side.mat, .mat .field { display: contents; }
  .mat.mirrored .seat-row { order: 1; }
  .mat.mirrored .active-row { order: 2; }
  .mat:not(.mirrored) .active-row { order: 4; }
  .mat:not(.mirrored) .seat-row { order: 5; }
  /* The bench is centred while there is room. The block's column never
     gets narrower than the block (min-content: its prize row and chips, which
     keep one line), nor the discard's narrower than its card, so when room
     is short the bench moves off centre rather than covering either (the
     card size, --cw-w in App.svelte, shrinks first). */
  .seat-row {
    --disc-min: calc(var(--cw) * 0.62 + 2 * var(--space-1));
    display: grid;
    grid-template-columns: minmax(var(--disc-min), 1fr) auto minmax(min-content, 1fr);
    grid-template-areas: 'discard bench block';
    align-items: center;
    gap: var(--space-5);
  }
  .mirrored .seat-row { grid-template-columns: minmax(min-content, 1fr) auto minmax(var(--disc-min), 1fr); grid-template-areas: 'block bench discard'; }
  .mat .bench {
    grid-area: bench;
    flex-wrap: wrap;
    align-items: stretch;
    gap: var(--space-3);
    padding: 10px var(--space-3);
    border-radius: var(--radius-l);
  }
  /* The player block: name, prize pips, pile chips; at the mat's edge,
     the opponent's reading from the left, yours from the right. */
  .block {
    grid-area: block;
    justify-self: end;
    min-width: 0;
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: var(--space-2);
  }
  .mirrored .block { justify-self: start; align-items: flex-start; }
  .seat-name {
    display: flex;
    justify-content: flex-end;
    flex-wrap: wrap;
    align-items: center;
    gap: 0 var(--space-2);
    font-size: max(var(--fs-ui-title), 1.15em);
    color: var(--mat-ink);
  }
  .mirrored .seat-name { justify-content: flex-start; }
  .seat-name strong { font-weight: var(--fw-ui-title); }
  .seat-dot { width: 0.7em; height: 0.7em; border-radius: 50%; background: var(--seat-p1-mat); }
  .mirrored .seat-dot { background: var(--seat-p2-mat); }
  /* "you" before your name; the opponent's status after theirs. */
  .you, .status { font-size: max(var(--fs-ui-s), 0.85em); color: var(--mat-muted); }
  .status.acting, .status.deciding { color: var(--accent); }
  .status.stopped { color: var(--damage-ink); }
  /* Prize pips: six slots in the player's colour, filled for each prize
     still to take, with the count on their inner side and the label
     "Prizes" outside them. Each pip is a button a little larger than the
     pip it draws. */
  :is(.mat, .wide) .prizes {
    --seat-c: var(--seat-p1-mat);
    display: flex;
    flex-direction: row-reverse;
    align-items: center;
    gap: var(--space-1);
    color: var(--mat-ink);
  }
  :is(.mat, .wide).mirrored .prizes { --seat-c: var(--seat-p2-mat); flex-direction: row; }
  :is(.mat, .wide) .prizes .what { min-width: 3.8em; font-size: max(var(--fs-ui-s), 0.85em); color: var(--mat-muted); }
  .mat:not(.mirrored) .prizes .what { text-align: right; }
  .pips { display: flex; }
  .pip {
    display: grid;
    place-items: center;
    padding: 0 var(--space-1);
    border: 0;
    border-radius: var(--radius-xs);
    background: none;
  }
  .pip:hover:not(:disabled) { border: 0; box-shadow: inset 0 0 0 1px var(--mat-slot-line); }
  /* A taken pip, or the other player's in play, is drawn as it is, not
     faded as a disabled button. */
  .pip:disabled { opacity: 1; }
  :is(.mat, .wide) .prize {
    width: max(12px, 0.85em);
    aspect-ratio: 3 / 4;
    border-radius: 3px;
    background: var(--seat-c);
    box-shadow: inset 0 0 0 1.5px var(--seat-c);
  }
  :is(.mat, .wide) .prize.taken { background: transparent; }
  /* The count opens the prize cards: a ghost Button (a ui component, so
     its box is set through :global; plain CSS outranks its layered
     Tailwind classes), the size the plain count had before the restyle. */
  :is(.mat, .wide) .prizes :global(.count) {
    height: auto;
    gap: 0;
    padding: 0.15em 0.3em;
    border: 0;
    border-radius: var(--radius-xs);
    font: var(--fw-num) max(var(--fs-num), 1em) var(--font-mono);
    white-space: nowrap;
    transition-property: color, background-color, border-color, box-shadow;
  }
  /* " prizes" after the count, shown on touch screens: its leading space
     kept (white-space: pre), as the count is a flex box now, which would
     drop it. */
  :is(.mat, .wide) .prizes .unit { display: none; white-space: pre; }
  /* Pile buttons: the opponent's hand, then the deck, the discard and the
     Lost Zone, each with its count. Outline Buttons, the chips' size of
     before the restyle: the outline's 1px border comes out of the
     padding, so the width is the same. */
  .mat .piles { display: flex; gap: 6px; }
  .mat .piles :global(.chip) {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 0;
    height: auto;
    min-height: max(28px, 2.3em);
    padding: 0 calc(0.75em - 1px);
    border-radius: var(--radius-s);
    border-width: 1px;
    font: var(--fw-ui) max(var(--fs-ui-s), 0.85em) var(--font-sans);
    white-space: nowrap;
    transition-property: color, background-color, border-color, box-shadow;
  }
  .mat .piles .label { display: inline-flex; align-items: center; gap: 0.35em; font-size: inherit; color: inherit; }
  .mat .piles b { font-family: var(--font-mono); font-weight: var(--fw-num); }
  /* The top of the discard pile, at the other end of the row: its card,
     captioned "Top of discard" over the card's name. */
  /* It fills its column (a container, so its caption can give way when
     the column is down to the card: the bench never covers it). */
  .discard-top {
    grid-area: discard;
    justify-self: stretch;
    container-type: inline-size;
    min-width: 0;
    max-width: 100%;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-1);
    border-radius: var(--radius-s);
    cursor: pointer;
  }
  .mirrored .discard-top { flex-direction: row-reverse; text-align: right; }
  .discard-top :global(.card) { box-shadow: none; }
  /* An empty discard: a dashed outline drawn inside the box, so the box
     keeps its size. */
  .slot-box {
    flex: none;
    width: calc(var(--cw) * 0.62);
    aspect-ratio: 63 / 88;
    border-radius: var(--radius-xs);
    background: var(--mat-slot);
    outline: 1px dashed var(--ui-border);
    outline-offset: -1px;
  }
  .caption { display: flex; flex-direction: column; gap: 2px; min-width: 0; font-size: max(var(--fs-ui-s), 0.85em); }
  .caption .what { color: var(--mat-muted); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  /* Down to its card, the column drops the caption rather than spill it. */
  @container (max-width: 140px) {
    .caption { display: none; }
  }
  .caption strong { font-weight: var(--fw-ui-title); color: var(--mat-ink); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  /* The narrow board (timeline docked below): the count spelled out
     beside the pips ("4 prizes"), no "Prizes" label, and the chips in a
     grid, each label at the left and its count at the right: the
     opponent's four two by two, your three in a row. */
  :global(.app.panel-bottom) .mat .prizes .what { display: none; }
  :global(.app.panel-bottom) .mat .prizes .unit { display: inline; }
  :global(.app.panel-bottom) .mat .piles { display: grid; grid-template-columns: repeat(3, auto); }
  :global(.app.panel-bottom) .mat.mirrored .piles { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  :global(.app.panel-bottom) .mat .piles .label { flex: 1; justify-content: space-between; gap: 0.8em; }
  :global(.app.panel-bottom) .mat .piles :global(.chip) { min-height: max(30px, 2.5em); }
  /* The landscape mat on a touch screen (today's mat no longer shows on
     one): the count spelled out beside the pips, no "Prizes" label, and
     the pips one ghost Button, a fingertip tall, that opens the prizes;
     the pips inside it are drawn as before. */
  @media (pointer: coarse) {
    .wide .prizes .what { display: none; }
    .wide .prizes .unit { display: inline; }
    .wide .prizes :global(.count) { min-height: var(--touch-target); min-width: var(--touch-target); border-radius: var(--space-2); }
    .wide .prizes :global(.pips) {
      display: flex;
      align-items: center;
      gap: 0;
      height: auto;
      min-height: var(--touch-target);
      padding: 0;
      border: 0;
      border-radius: var(--space-2);
      transition-property: color, background-color, border-color, box-shadow;
    }
    .pip { padding: 0 3px; }
    .wide .prize { width: 11px; }
  }

  /* The landscape mat: one row, the bench on its zone in the middle, the
     prize pips at one end and the piles at the other. Smaller piles and
     prizes leave the bench and the Active Spots the room. */
  .side.wide {
    display: grid;
    grid-template-columns: 1fr auto 1fr;
    grid-template-areas: 'prizes bench piles';
    align-items: center;
    /* The side columns keep at least mat-gap-side from the Bench
       (App.svelte's --gap-side). */
    gap: var(--gap-side, calc(var(--cw) * 0.24));
    padding: 0 12px;
    width: 100%;
  }
  .side.wide.mirrored { grid-template-areas: 'piles bench prizes'; }
  .wide .bench { grid-area: bench; flex-wrap: nowrap; align-items: stretch; padding: calc(var(--cw) * 0.03) calc(var(--cw) * 0.05); }
  .wide .bench :global(.slot) { width: calc(var(--cw) * 1.05); }
  /* The prizes: the label at the mat's edge and the count towards the
     bench, as on today's mat. */
  .side.wide .prizes { grid-area: prizes; flex-direction: row; justify-self: start; }
  .side.wide.mirrored .prizes { flex-direction: row-reverse; justify-self: end; }
  .side.wide.mirrored .prizes .what { text-align: right; }
  .wide .piles { grid-area: piles; display: flex; gap: calc(var(--cw) * 0.11); justify-self: end; align-items: stretch; }
  .wide.mirrored .piles { flex-direction: row-reverse; justify-self: start; }
  /* A pile is a recessed box holding its top card, its count under it. */
  .wide .pile {
    min-width: calc(var(--cw) * 0.75);
    min-height: calc(var(--cw) * 0.62 * 1.4 + 8px);
    border-radius: var(--radius-s);
    background: var(--mat-slot);
    box-shadow: inset 0 0 0 1px var(--mat-slot-line);
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 4px;
    padding: 4px;
    cursor: pointer;
  }
  .wide .pile.deck :global(.card),
  .wide .pile :global(.card:not(.sm)) { --w: calc(var(--cw) * 0.7); }
  .label { font-size: 0.8em; color: var(--mat-muted); white-space: nowrap; }
  .wide .label b { font-family: var(--font-mono); font-weight: var(--fw-num); color: var(--mat-ink); }

  /* Phone upright (layout A): each half's three parts (the counters, the
     Bench and the Active) are cells of the board's grid (App.svelte), so
     the section takes no box of its own. The two Actives share a row,
     yours first; each part is 12px in from the screen's edges, the
     Actives 4px apart. The Bench sits on a 12px-cornered zone, 8px inside
     and between the cards, its empty spots shown, and scrolls sideways, a
     finger swiping it as in the hand. */
  .side.phone { display: contents; }
  .phone.mirrored > :global(.counters) { grid-area: oppc; }
  .phone.mirrored > .bench-wrap { grid-area: oppb; }
  .phone.mirrored > .active-row { grid-area: acto; margin-left: 2px; }
  .phone:not(.mirrored) > .active-row { grid-area: actm; margin-right: 2px; }
  .phone:not(.mirrored) > .bench-wrap { grid-area: myb; }
  .phone:not(.mirrored) > :global(.counters) { grid-area: myc; }
  /* The compact form under 420px wide: your counters share their row with
     Coin and End turn, so their gaps close to 4px and the bar loses its
     right padding (the chips keep 44px; App/Strip make End turn an icon). */
  @media (max-width: 419.98px) {
    :global(.app[data-layout='phone-compact']) .phone:not(.mirrored) > :global(.counters) { gap: 4px; padding-right: 4px; }
  }
  .bench-wrap { position: relative; min-width: 0; margin: 0 var(--space-3); }
  /* Phone sideways: your counters sit at the foot of the left column; the
     card rows keep 4px in, their Bench zones 2px inside above and below
     (4px at the sides) and the Actives 4px apart, so four card rows fit a
     short screen. */
  :global(.app[data-layout='phone-sideways']) .phone:not(.mirrored) > :global(.counters) { align-self: end; }
  :global(.app[data-layout='phone-sideways']) .bench-wrap { margin: 0 var(--space-1); }
  :global(.app[data-layout='phone-sideways']) .phone .bench { padding: 2px var(--space-1); }
  :global(.app[data-layout='phone-sideways']) .phone > .active-row { margin: 0 var(--space-1); }
  .phone .bench {
    flex-wrap: nowrap;
    justify-content: safe center;
    align-items: flex-start;
    overflow-x: auto;
    padding: var(--space-2);
    gap: var(--space-2);
    border-radius: 12px;
    scrollbar-width: none;
  }
  .phone .bench :global(.pile),
  .phone .bench :global(.card) { touch-action: pan-x; }
  .phone .active-row { margin: 0 var(--space-3); min-width: 0; }
  .more {
    position: absolute;
    right: 0;
    top: 50%;
    translate: 0 -50%;
    padding: 4px 8px;
    border-radius: var(--radius-m) 0 0 var(--radius-m);
    background: var(--mat-strip);
    color: var(--mat-ink);
    font: var(--fw-num) var(--fs-num-s) var(--font-mono);
    pointer-events: none;
  }
  @media (pointer: coarse) {
    .wide .pile { min-width: 44px; min-height: 44px; }
  }

  /* A tablet held upright: the section takes no box of its own; its bar
     and Bench are cells of the board's grid (App.svelte). The Bench sits
     centred on its zone, 0.11 of a card width between the cards; five
     fill the width (TABLET_UP in lib/layout.js), a longer Bench wraps. */
  .side.upright { display: contents; }
  .upright.mirrored > :global(.player-bar) { grid-area: oppbar; }
  .upright.mirrored > .bench { grid-area: oppb; }
  .upright:not(.mirrored) > .bench { grid-area: myb; }
  .upright:not(.mirrored) > :global(.player-bar) { grid-area: mybar; }
  .upright .bench {
    justify-self: center;
    flex-wrap: wrap;
    align-items: flex-end;
    max-width: calc(100% - 2 * var(--space-3));
    padding: calc(var(--cw) * 0.05) calc(var(--cw) * 0.08);
  }
</style>
