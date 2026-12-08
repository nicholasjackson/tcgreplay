<script>
  // A player's piles as counters, for the phone board: the deck, discard,
  // Lost Zone and prizes as outline buttons, and each hand's count. A
  // counter opens its pile, the deck's actions or the prizes, and the pile
  // counters take dropped cards as the piles do. The Prizes counter is
  // filled with its player's colour, and sits at your bar's start, the
  // opponent's end.
  import { app, openSheet } from '../lib/store.svelte.js';
  import { deckMenu, dropOnZone } from '../lib/actions.js';
  import { dropZone } from '../lib/pointer.svelte.js';
  import { Button } from '$lib/components/ui/button/index.js';

  // edge marks the bar whose bottom a phone's card-menu drawer starts at
  // (ActionSheet), so the top of the board stays in view.
  let { seat, name, edge = false } = $props();

  const side = $derived(app.board.sides[seat]);
  const mine = $derived(seat === app.human);
  const pile = (zone) => dropZone(zone, (data) => dropOnZone(data, zone));
  const open = (kind, zone) => (app.modal = { kind, seat, zone });
  // Phone sideways (layout B): the counters are a two-across grid in the
  // board's left column, Prizes first, then the opponent's hand count (your
  // hand is on the board), the deck, discard and Lost Zone.
  const grid = $derived(app.shape === 'phone-sideways');
</script>

<!-- Each counter names its pile, then counts it; the count shows on top.
     The attachments pass through Button's rest props onto its <button>,
     so a pile counter is still a drop zone. -->
{#snippet prizes()}
  <Button variant="outline" class="chip prize-chip {seat}" onclick={() => open('prizes')}><small>Prizes</small> <b>{side.prizes_left}</b></Button>
{/snippet}

{#snippet hand()}
  <Button variant="outline" class="chip" aria-label="Hand {side.hand_count}" onclick={() => open('hand')}><small>Hand</small> <b>{side.hand_count}</b></Button>
{/snippet}

<div class="counters" class:grid data-fit={grid ? 'span' : undefined} data-drawer-edge={edge || undefined} role="group" aria-label="{seat} counters">
  <span class="name">{name}</span>
  {#if mine || grid}{@render prizes()}{/if}
  {#if !mine}
    {@render hand()}
  {/if}
  <Button variant="outline" class="chip" {@attach pile('deck')} onclick={(ev) => openSheet(ev, () => deckMenu(seat))}><small>Deck</small> <b>{side.deck_count}</b></Button>
  <Button variant="outline" class="chip" {@attach pile('discard')} onclick={() => open('pile', 'discard')}><small>Discard</small> <b>{side.discard.length}</b></Button>
  <Button variant="outline" class="chip" {@attach pile('lost')} onclick={() => open('pile', 'lost')}><small>Lost</small> <b>{side.lost?.length ?? 0}</b></Button>
  {#if !mine && !grid}{@render prizes()}{/if}
  <!-- Your hand's count ends your bar, as the phone design has it, clear
       of the hand's cards. -->
  {#if mine && !grid}{@render hand()}{/if}
</div>

<style>
  /* One row of five counters sharing the width, 6px apart, each its count
     over its label. The player's name is for screen readers: the bar's
     place on the mat says whose it is. */
  .counters {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 0 var(--space-3);
    font-size: var(--fs-ui);
    color: var(--mat-ink);
  }
  .name { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
  /* The counters are outline Buttons (ui components): their box is set
     here, through :global, since plain CSS outranks the components'
     layered Tailwind classes. The heights and widths are the chips' of
     before the restyle (a fingertip tall, the row's width shared); the
     outline's 1px border sits inside them (border-box). Only colour and
     border move with hover, so the board's card size never sees a
     control resize. */
  .counters :global(.chip) {
    display: inline-flex;
    flex-direction: column-reverse;
    align-items: center;
    justify-content: center;
    gap: 1px;
    flex: 1 1 0;
    height: auto;
    min-height: var(--touch-target);
    min-width: 44px;
    padding: 0 1px;
    border-radius: var(--space-2);
    font-size: var(--fs-13);
    line-height: 1;
    white-space: nowrap;
    color: var(--ui-foreground);
    transition-property: color, background-color, border-color, box-shadow;
  }
  /* The Prizes counter keeps its player's fill (outranking the outline's
     own); :where keeps the drop light (app.css) able to light it. */
  :where(.counters) :global(.prize-chip.p1) { background: var(--prize-chip-p1); }
  :where(.counters) :global(.prize-chip.p2) { background: var(--prize-chip-p2); }
  .counters small { font-size: var(--fs-10); font-weight: var(--fw-ui); color: var(--ui-muted-foreground); }
  .counters b { font: var(--fw-num) var(--fs-14) var(--font-mono); }
  /* Layout B's grid: two 48px columns of fingertip chips, 4px apart, 8px
     in from the screen's (safe area's) edge. */
  .counters.grid {
    display: grid;
    grid-template-columns: repeat(2, 48px);
    align-content: start;
    gap: 4px;
    padding: 0 0 0 var(--space-2);
  }
  .counters.grid :global(.chip) { min-width: 0; }
</style>
