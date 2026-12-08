<script>
  // A player's bar on the tablet held upright (design shadcn-duo, "Tablet,
  // upright"), one line above or below their Bench: the name, the prizes
  // (one fingertip-sized button of pips and the count, opening the prize
  // view), the Hand, Deck, Discard and Lost Zone as outline buttons, and
  // the top of the discard. Each pile button opens its pile (the deck its
  // actions) and takes dropped cards, as the piles do; so does the top of
  // the discard, whose card drags off. The name gives way first when the
  // line is short.
  import { app, openSheet } from '../lib/store.svelte.js';
  import { deckMenu, dropOnZone } from '../lib/actions.js';
  import { dropZone } from '../lib/pointer.svelte.js';
  import Card from './Card.svelte';
  import { Button } from '$lib/components/ui/button/index.js';

  // status is the opponent's status word ("waiting"), if any.
  let { seat, name = seat, mirrored = false, status = '' } = $props();

  const side = $derived(app.board.sides[seat]);
  const pile = (zone) => dropZone(zone, (data) => dropOnZone(data, zone));
  const open = (kind, zone) => (app.modal = { kind, seat, zone });
  const deck = (ev, pointerType) => openSheet(ev, () => deckMenu(seat), pointerType);
  const top = $derived(side.discard.length ? side.discard[side.discard.length - 1] : null);
  // pips are the six prize pips: the prizes still to take first, then the
  // taken ones, drawn hollow.
  const pips = $derived([...side.prizes.filter((p) => p.card), ...side.prizes.filter((p) => !p.card)]);
</script>

<!-- The "{seat} counters" group, as the phone's counters are named, so the
     specs' pile() finds its buttons either way. The attachments pass
     through Button's rest props onto its <button>. -->
<div class="player-bar {seat}" class:mirrored role="group" aria-label="{seat} counters">
  <span class="who">
    {#if mirrored}
      <span class="seat-dot" aria-hidden="true"></span><strong>{name}</strong>{#if status}<span class="status {app.opponent}">{status}</span>{/if}
    {:else}
      <span class="you">you</span><strong>{name}</strong><span class="seat-dot" aria-hidden="true"></span>
    {/if}
  </span>
  <span class="prizes" role="group" title="{side.prizes_left} prizes left" aria-label="Prizes: {side.prizes_left} left">
    <Button variant="ghost" class="pips" aria-label="Open the prizes: {side.prizes_left} left" onclick={() => open('prizes')}>
      {#each pips as p (p.slot)}<span class="prize" class:taken={!p.card}></span>{/each}
      <b class="count" aria-hidden="true">{side.prizes_left}</b>
    </Button>
  </span>
  <Button variant="outline" class="chip" aria-label="Hand {side.hand_count}" onclick={() => open('hand')}><small>Hand</small> <b>{side.hand_count}</b></Button>
  <Button
    variant="outline"
    class="chip"
    {@attach pile('deck')}
    onclick={deck}
    oncontextmenu={(ev) => { ev.preventDefault(); deck(ev, 'mouse'); }}
  ><small>Deck</small> <b>{side.deck_count}</b></Button>
  <Button variant="outline" class="chip" {@attach pile('discard')} onclick={() => open('pile', 'discard')}><small>Discard</small> <b>{side.discard.length}</b></Button>
  <Button variant="outline" class="chip" {@attach pile('lost')} onclick={() => open('pile', 'lost')}><small>Lost</small> <b>{side.lost?.length ?? 0}</b></Button>
  <!-- The top of the discard: its card, cropped to the bar's height (the
       name and the top of the art), or an empty box. -->
  <div
    class="discard-top"
    {@attach pile('discard')}
    role="button"
    tabindex="0"
    aria-label="Top of discard: {top?.name || 'empty'}"
    onclick={() => open('pile', 'discard')}
    onkeydown={(ev) => ev.key === 'Enter' && open('pile', 'discard')}
  >
    {#if top}
      <Card card={top} size="sm" from="{seat}:discard" onclick={() => open('pile', 'discard')} />
    {:else}
      <span class="slot-box" aria-hidden="true"></span>
    {/if}
  </div>
</div>

<style>
  /* One line, 12px in from the screen's edges: the name taking what is
     left (it truncates), then the prizes, the four pile buttons and the
     top of the discard, each a fingertip tall. */
  .player-bar {
    --seat-c: var(--seat-p1-mat);
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    margin: 0 var(--space-3);
    color: var(--mat-ink);
    font-size: var(--fs-ui);
  }
  .player-bar.p2 { --seat-c: var(--seat-p2-mat); }
  .who {
    flex: 1 1 0;
    min-width: 0;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-size: var(--fs-ui-title);
    white-space: nowrap;
  }
  .who strong { min-width: 0; overflow: hidden; text-overflow: ellipsis; font-weight: var(--fw-ui-title); }
  .seat-dot { flex: none; width: 0.7em; height: 0.7em; border-radius: 50%; background: var(--seat-c); }
  .you, .status { flex: none; font-size: var(--fs-ui-s); color: var(--mat-muted); }
  .status.acting, .status.deciding { color: var(--accent); }
  .status.stopped { color: var(--damage-ink); }
  /* The prizes: one ghost Button, a fingertip tall, of six pips in the
     player's colour (hollow once taken) and the count. */
  .prizes { flex: none; display: flex; }
  .prizes :global(.pips) {
    display: flex;
    align-items: center;
    gap: 3px;
    height: auto;
    min-height: var(--touch-target);
    padding: 0 var(--space-2);
    border-radius: var(--space-2);
    transition-property: color, background-color, border-color, box-shadow;
  }
  .prize {
    width: 11px;
    aspect-ratio: 3 / 4;
    border-radius: 3px;
    background: var(--seat-c);
    box-shadow: inset 0 0 0 1.5px var(--seat-c);
  }
  .prize.taken { background: transparent; }
  .count { margin-left: var(--space-1); font: var(--fw-num) var(--fs-num) var(--font-mono); }
  /* The pile buttons: outline Buttons (ui components, so their box is set
     through :global), each its label and count on one line. Only colour
     moves with hover, so the board's card size never sees one resize. */
  .player-bar :global(.chip) {
    flex: none;
    display: inline-flex;
    align-items: baseline;
    gap: 0.4em;
    height: auto;
    min-height: var(--touch-target);
    min-width: var(--touch-target);
    align-content: center;
    padding: 0 calc(var(--space-3) - 1px);
    border-radius: var(--space-2);
    font-size: var(--fs-13);
    line-height: calc(var(--touch-target) - 2px);
    white-space: nowrap;
    color: var(--ui-foreground);
    transition-property: color, background-color, border-color, box-shadow;
  }
  .player-bar small { font-size: var(--fs-12); font-weight: var(--fw-ui); color: var(--ui-muted-foreground); }
  .player-bar b { font: var(--fw-num) var(--fs-14) var(--font-mono); }
  /* The top of the discard: a card 0.62 of a card width wide, cropped to
     the bar's fingertip height, so the bar stays one button tall. */
  .discard-top {
    flex: none;
    width: max(var(--touch-target), calc(var(--cw) * 0.62));
    height: var(--touch-target);
    overflow: hidden;
    border-radius: var(--radius-xs);
    cursor: pointer;
  }
  .discard-top :global(.card) { --w: max(var(--touch-target), calc(var(--cw) * 0.62)); box-shadow: none; }
  .slot-box {
    display: block;
    width: 100%;
    height: 100%;
    border-radius: var(--radius-xs);
    background: var(--mat-slot);
    outline: 1px dashed var(--ui-border);
    outline-offset: -1px;
  }
</style>
