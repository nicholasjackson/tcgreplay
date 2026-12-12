<script>
  // The middle of the mat: Stadium, turn, coin, a play area to drop
  // Trainers on, lingering effects and the turn buttons. On the landscape
  // mat (app.wide) it is the middle row and holds both Active Spots too:
  // the Stadium, your Active, "vs", the opponent's Active, the controls.
  import { app, canAct, cardInfo, oppActing } from '../lib/store.svelte.js';
  import { dropOnZone, endTurn, seatArgs } from '../lib/actions.js';
  import { dropZone } from '../lib/pointer.svelte.js';
  import { act } from '../lib/ws.js';
  import Card from './Card.svelte';
  import Stack from './Stack.svelte';
  import { Badge } from '$lib/components/ui/badge/index.js';
  import { Button } from '$lib/components/ui/button/index.js';
  import CoinsIcon from '@lucide/svelte/icons/coins';
  import EndTurnIcon from '@lucide/svelte/icons/arrow-right-to-line';
  import XIcon from '@lucide/svelte/icons/x';

  const b = $derived(app.board);
  const snap = $derived(app.snap);
  const setup = $derived(b.phase === 'setup');
  const myTurn = $derived(b.turn_open && b.current === app.human);
  // zone makes the Stadium or the play area a drop zone.
  const zone = (name) => dropZone(name, (data) => dropOnZone(data, name));
  async function flip() {
    const r = await act('coin_flip', { n: 1 });
    if (Array.isArray(r)) app.caption = `Coin: ${r.join(', ')}`;
    setTimeout(() => (app.caption = ''), 2000);
  }
  // In review mode the controls act for whoever's turn it is.
  const review = $derived(snap?.mode === 'review');
  const actor = $derived(review && b.current ? b.current : app.human);
  const nameOf = (seat) => b.sides?.[seat]?.name || (seat === app.human ? 'You' : app.assistant);
  // A phone's strip is one row, with whose turn it is beside the Stadium.
  const phone = $derived(app.layout === 'phone');
  // The compact phone form has no strip of its own: its Stadium sits
  // between the Actives and its controls beside your counters. Nor has
  // phone sideways (layout B): its Stadium starts the Actives' row and its
  // controls, with the turn tag, stand at the foot of the right column.
  const sideways = $derived(app.shape === 'phone-sideways');
  const short = $derived(app.shape === 'phone-compact' || sideways);
  const wide = $derived(app.wide && !phone);
  // A tablet held upright: both Actives are a row of their own above the
  // strip, captioned as on the landscape mat; the strip is today's bar,
  // a row of the board's grid.
  const upright = $derived(app.shape === 'tablet-upright');
  // spotName captions an Active Spot with whose it is.
  const spotName = (seat) => (b.sides?.[seat]?.name ? `${b.sides[seat].name}'s Active` : seat === app.human ? 'Your Active' : `${app.assistant}'s Active`);
  // The two halves of a pair-played Stadium form one picture, left half the
  // lower collector number, so they show in print order whichever was
  // played first: turned a quarter anticlockwise, the left half ends up
  // at the bottom.
  const halves = $derived.by(() => {
    if (!b.stadium?.pair) return [];
    const both = [b.stadium, b.stadium.pair];
    return both.sort((x, y) => (x.def || '').localeCompare(y.def || '', undefined, { numeric: true }));
  });
  // whoseTurn names the player whose turn it is: "Your turn".
  function whoseTurn() {
    return b.current === app.human ? 'Your turn' : `${nameOf(b.current)}'s turn`;
  }
  // step is the step of the turn the board knows it is in: an attack
  // left open (its compound action not yet ended) is the attack step. The
  // playmat records no other steps, so otherwise none is shown.
  const step = $derived.by(() => {
    if (!snap?.open_action || !b.turn_open) return '';
    const label = snap.log?.findLast((l) => l.action === snap.open_action)?.label || '';
    const [, move] = label.split(': ');
    if (!move) return '';
    const top = b.sides?.[b.current]?.active?.pokemon?.at(-1);
    const attacks = cardInfo(top?.def)?.attacks || [];
    return attacks.some((a) => a.name === move) ? 'attack step' : '';
  });
  // coins is the last flip's result: "H T".
  const coins = () => b.last_coins.map((c) => (c === 'heads' ? 'H' : 'T')).join(' ');
  // compact shows the coin as an icon alone: on a phone or touch screen.
  const compact = $derived(phone || app.layout === 'tablet');
</script>

<!-- Today's mat and the phone: one strip across the mat, the Stadium at
     the left, the turn in the middle and the turn buttons at the right. The
     landscape mat's middle row also holds both Active Spots. -->
{#snippet actives(cls)}
  <div class="actives {cls}">
    {#each [app.human, app.claude] as seat, i (seat)}
      {#if i}<span class="vs" aria-hidden="true">vs</span>{/if}
      <figure class="spot {seat}">
        <Stack {seat} slot="active" stack={b.sides[seat].active} label="{seat} Active" />
        <figcaption>{spotName(seat)}</figcaption>
      </figure>
    {/each}
  </div>
{/snippet}
{#if upright}{@render actives('upright')}{/if}
<div class="strip" class:phone class:short class:sideways class:setup class:wide class:upright class:bar={!phone && !wide}>
  <div class="stadium" class:pair={!!b.stadium?.pair} class:empty={!b.stadium} {@attach zone('stadium')} role="region" aria-label="Stadium">
    {#if b.stadium?.pair}
      <!-- A Stadium played as a pair stands as one card, as TCG Live shows
           it: its two halves joined edge to edge into one picture, turned a
           quarter so it fills a single Stadium's place, with one outline and
           shadow and a hairline seam. Each half is still its own card to
           tap, drag or zoom. -->
      <div class="joined" class:sm={!wide} aria-label="{b.stadium.name} (pair)" role="group">
        {#each halves as half, i (half.iid)}
          <div class="half" class:top={i === 1}>
            <Card card={half} rotate={-90} lift={false} from="stadium" />
          </div>
        {/each}
      </div>
    {:else if b.stadium}
      <Card card={b.stadium} size={wide ? 'lg' : 'sm'} from="stadium" />
    {:else}
      <span>Stadium</span>
    {/if}
  </div>
  {#if phone && !short}
    <!-- A phone's turn tag and whose turn it is, over the Stadium's
         name. -->
    <!-- The name is part of the Stadium's tap target (its 30px thumbnail
         alone is under a fingertip wide): a tap opens the card, as a tap
         on the thumbnail does. -->
    <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
    <span class="phone-mid" onclick={() => b.stadium && (app.zoom = b.stadium)}>
      <span class="turn phone-turn" class:mine={myTurn}>{#if setup}<strong>Setup</strong>{:else}<Badge class="tag font-mono bg-(--brand-navy) text-(--turn-tag-ink)">T{b.turn}</Badge> <strong>{whoseTurn()}</strong>{/if}</span>
      {#if b.stadium}
        <span class="stadium-name"><small>Stadium</small><strong>{b.stadium.name}{#if b.stadium.pair}<span class="pair-note">{' · pair'}</span>{/if}</strong></span>
      {/if}
    </span>
  {:else if !phone && !wide && b.stadium}
    <span class="stadium-name"><small>Stadium</small><strong>{b.stadium.name}{#if b.stadium.pair}<span class="pair-note">{' · pair'}</span>{/if}</strong></span>
  {/if}

  {#if wide}{@render actives('')}{/if}

  <div class="controls" data-fit={sideways ? 'span' : undefined}>
    {#if sideways}
      <!-- Layout B's turn tag, over the turn buttons, with whose turn it
           is for a screen reader. -->
      <div class="turn side-turn" class:mine={myTurn}>
        {#if setup}<strong>Setup</strong>{:else}<Badge class="tag font-mono bg-(--brand-navy) text-(--turn-tag-ink)">T{b.turn}</Badge><span class="sr-only">{whoseTurn()}</span>{/if}
      </div>
    {/if}
    {#if !phone}
      <!-- The turn tag and whose turn it is (a phone shows them in its
           header, or beside the Stadium on a short phone). The landscape
           mat spells the turn out. -->
      <div class="status">
        {#if setup}
          <div class="turn" class:mine={myTurn}>Setup</div>
        {:else if wide}
          <div class="turn" class:mine={myTurn}><Badge class="tag font-mono bg-(--brand-navy) text-(--turn-tag-ink)">Turn {b.turn}</Badge> · <strong>{whoseTurn()}</strong></div>
        {:else}
          <div class="turn" class:mine={myTurn}><Badge class="tag font-mono bg-(--brand-navy) text-(--turn-tag-ink)">T{b.turn}</Badge> <strong>{whoseTurn()}</strong>{#if step}<span class="step">{`· ${step}`}</span>{/if}</div>
        {/if}
      </div>
    {/if}

    <!-- The turn buttons: secondary Buttons (the mat chip), the one that
         moves the game on (I go first, End turn) the primary, which the
         mat scope makes End turn's colour. -->
    <div class="buttons">
      <Button variant="secondary" class="coin" onclick={flip} title="Flip a coin" aria-label={b.last_coins?.length ? `Flip coin (last: ${coins()})` : 'Flip coin'}>
        <CoinsIcon aria-hidden="true" />
        {#if b.last_coins?.length}<span class="result">{coins()}</span>{:else if !compact}<span>Flip coin</span>{/if}
      </Button>
      {#if setup}
        <Button variant="secondary" onclick={() => act('mulligan')}>Mulligan</Button>
        <Button class="lead" onclick={() => act('start_game', { first: app.human })}>I go first</Button>
        <Button variant="secondary" onclick={() => act('start_game', { first: app.claude })}>{app.assistant} {phone ? 'first' : 'goes first'}</Button>
      {:else}
        {#if snap?.open_action}
          <Button variant="secondary" onclick={() => act('end_action')} title="Close the open compound action ({snap.open_action})" disabled={oppActing()}>End action</Button>
        {/if}
        <!-- Draw shows only when it applies: when the player may act, and
             not in the attack step. A phone's strip has no room for it, as
             its design has it: there the Deck counter's menu draws. Phone
             sideways has the room, in its right column. -->
        {#if canAct() && !step && (!phone || sideways)}
          <Button variant="secondary" onclick={() => act('draw', { n: 1, ...seatArgs(actor) })}>
            {actor === app.human ? 'Draw' : `Draw for ${nameOf(actor)}`}
          </Button>
        {/if}
        <Button class="lead end-turn" onclick={() => endTurn(actor)} disabled={(!myTurn && !review) || oppActing()}>
          {#if short && !sideways}<EndTurnIcon class="end-icon" aria-hidden="true" />{/if}
          <span class="end-label">{actor === app.human ? 'End turn' : `End ${nameOf(actor)}'s turn`}</span>
        </Button>
      {/if}
    </div>

    {#if app.dragging?.kind === 'card'}
      <div class="play" {@attach zone('play')} role="region" aria-label="Play area">
        Drop here to play
      </div>
    {/if}

    {#if b.effects?.length}
      <div class="effects">
        {#each b.effects as e (e.id)}
          <span class="effect" title="{e.id} from {e.source || '?'}">
            {e.text} · {e.seat}{#if e.until_turn} · until end of T{e.until_turn} · {nameOf(e.until_seat)}{/if}
            <Button variant="ghost" size="icon-xs" onclick={() => act('remove_effect', { name: e.id })} aria-label="Remove effect"><XIcon aria-hidden="true" /></Button>
          </span>
        {/each}
      </div>
    {/if}
  </div>
</div>

<style>
  .strip {
    position: relative;
    z-index: 2;
    color: var(--mat-ink);
    --muted: var(--mat-muted);
  }
  /* Today's mat: a strip across the mat between the two halves. */
  .strip.bar {
    order: 3;
    display: flex;
    align-items: center;
    gap: 14px;
    padding: var(--space-2) 10px;
    border-radius: var(--radius-l);
    background: var(--mat-strip);
    /* The panel's hairline (the mat scope's border), inset so it adds
       nothing to the strip's height. */
    box-shadow: inset 0 0 0 1px var(--ui-border);
  }
  /* The Stadium spot: a recessed box labelled "Stadium" when empty. */
  .stadium {
    flex: none;
    display: grid;
    place-items: center;
    border-radius: var(--radius-xs);
    color: var(--mat-muted);
    font-size: max(var(--fs-label), 0.85em);
    transition: background 0.15s;
  }
  .stadium.empty {
    width: calc(var(--cw) * 0.62);
    aspect-ratio: 63 / 88;
    background: var(--mat-slot);
    box-shadow: inset 0 0 0 1px var(--mat-slot-line);
    font-size: max(var(--fs-9), 0.7em);
  }
  @media (pointer: coarse) { .stadium.empty { width: max(44px, calc(var(--cw) * 0.62)); } }
  /* Today's mat: the Stadium is a thumbnail beside its name. */
  .bar .stadium :global(.card.sm), .bar .stadium.empty { --w: calc(var(--cw) * 0.48); width: var(--w); }
  .bar .stadium :global(.card.sm) { box-shadow: none; }
  .bar .joined.sm { --jw: calc(var(--cw) * 0.48); }
  .stadium-name { display: flex; flex-direction: column; min-width: 0; line-height: 1.3; }
  .stadium-name small { font-size: max(var(--fs-label), 0.92em); color: var(--mat-muted); }
  .stadium-name strong { font-size: max(var(--fs-ui), 1.08em); font-weight: var(--fw-ui-title); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .pair-note { font-weight: 400; color: var(--mat-muted); }
  /* A pair is one card the size of a single Stadium (--jw wide): each half,
     turned a quarter, is as tall as half the card, so its width is half the
     card's height (63/88 of a card is 0.698 of its width). The halves are
     centred a quarter and three quarters of the way down. One outline and
     shadow go round the pair, with a hairline seam between the halves. */
  .joined {
    --jw: calc(var(--cw) * 1.25);
    position: relative;
    width: var(--jw);
    aspect-ratio: 63 / 88;
    border-radius: calc(var(--jw) * 0.05);
    box-shadow: var(--shadow-card);
  }
  .joined::after {
    content: '';
    position: absolute;
    left: 0;
    right: 0;
    top: 50%;
    border-top: 1px solid var(--mat-slot-line);
    pointer-events: none;
  }
  .joined.sm { --jw: calc(var(--cw) * 0.62); }
  @media (pointer: coarse) { .joined.sm { --jw: max(44px, calc(var(--cw) * 0.62)); } }
  .joined .half { position: absolute; left: 50%; top: 75%; width: 0; height: 0; }
  .joined .half.top { top: 25%; }
  .joined :global(.card) {
    --w: calc(var(--jw) * 0.698);
    position: absolute;
    left: calc(var(--w) / -2);
    top: calc(var(--w) * 88 / 63 / -2);
    box-shadow: none;
  }
  .controls { display: flex; align-items: center; gap: var(--space-3); }
  .bar .controls { flex: 1; min-width: 0; }
  .status { display: flex; align-items: center; gap: var(--space-2); }
  .bar .status { flex: 1; justify-content: center; min-width: 0; }
  /* The turn tag, a Badge in Studio's turn-tag colours (from its
     classes), in mono, then whose turn it is. The Badge is a ui
     component: its box is set through :global, since plain CSS outranks
     its layered Tailwind classes, at the tag's size before the restyle. */
  .turn { display: flex; align-items: center; gap: var(--space-2); font-size: max(var(--fs-ui-title), 1.15em); white-space: nowrap; }
  .turn strong { font-weight: var(--fw-ui-title); }
  .step { color: var(--mat-muted); font-weight: var(--fw-ui); }
  .turn :global(.tag) {
    height: auto;
    padding: 0.2em 0.6em;
    border: 0;
    border-radius: var(--radius-xs);
    font: var(--fw-num) max(var(--fs-ui-s), 0.85em) var(--font-mono);
  }
  /* The turn buttons are Buttons, each the size its hand-drawn button had
     before the restyle: the padding, gap and font set here outrank the
     Button's size classes, and its 1px border is kept (transparent, or
     the primary's colour). Only colours move on hover or press. */
  .buttons { display: flex; align-items: center; gap: var(--space-2); flex-wrap: wrap; justify-content: flex-end; }
  .buttons :global(button) {
    gap: var(--space-1);
    height: auto;
    min-height: max(34px, 2.6em);
    padding: 0 0.9em;
    border-width: 1px;
    border-radius: var(--radius-s);
    font: 600 max(var(--fs-ui), 1.08em) var(--font-sans);
    white-space: nowrap;
    transition-property: color, background-color, border-color, box-shadow, opacity;
  }
  .buttons :global(button.lead) { border-color: var(--ui-primary); font-weight: 700; }
  .buttons :global(.coin svg) { width: 1.3em; height: 1.3em; flex: none; }
  .buttons .result { font-family: var(--font-mono); font-weight: var(--fw-num); }
  .play {
    position: absolute;
    inset: 0;
    z-index: 3;
    display: grid;
    place-items: center;
    border: 2px dashed var(--accent);
    border-radius: var(--radius-m);
    color: var(--mat-ink);
    background: var(--mat-strip);
    font-size: max(var(--fs-ui), 1em);
  }
  .effects { display: flex; gap: var(--space-1); flex-wrap: wrap; }
  .bar .effects { position: absolute; top: calc(100% + var(--space-1)); right: var(--space-3); z-index: 3; justify-content: flex-end; }
  .effect {
    display: inline-flex;
    align-items: center;
    background: var(--mat-chip);
    color: var(--mat-ink);
    box-shadow: inset 0 0 0 1px var(--mat-slot-line);
    font-size: max(var(--fs-ui-s), 0.92em);
    padding: 0.3em 0.6em;
    border-radius: var(--radius-pill);
  }
  /* Its remove button: a ghost icon Button a line of text tall (a
     fingertip on a touch screen, from the Button's own touch size). */
  .effect :global(button) { width: 1.4em; height: 1.4em; margin-left: 4px; border: 0; color: inherit; font-size: inherit; }
  .effect :global(svg) { width: 1em; height: 1em; }

  /* The landscape mat's middle row: the Stadium at the left, the two
     Active panels side by side, each edged in its seat's colour, and the
     turn controls at the right. The Actives are a little larger than the
     bench. */
  .strip.wide {
    display: grid;
    grid-template-columns: 1fr auto 1fr;
    align-items: center;
    gap: calc(var(--cw) * 0.3);
    /* Room above for the Active Spots' captions. */
    padding: 1.2em 12px 0;
  }
  .wide .stadium { justify-self: end; }
  .wide .stadium.empty { width: calc(var(--cw) * 1.1); }
  .wide .controls { position: relative; justify-self: start; flex-direction: column; align-items: flex-start; gap: calc(var(--cw) * 0.08); max-width: calc(var(--cw) * 2.8); }
  .wide .buttons { justify-content: flex-start; }
  /* The play area shows only during a drag; it floats under the controls
     so the row, and so every card, keeps its size. */
  .wide .play { position: absolute; inset: auto; top: calc(100% + 6px); left: 0; padding: 0.8em 1.2em; white-space: nowrap; }
  .wide :global(.card.lg) { --w: calc(var(--cw) * 1.1); }
  /* A pair-played Stadium matches a single Stadium on the landscape mat. */
  .wide .joined { --jw: calc(var(--cw) * 1.1); }
  /* The Actives' row: your panel, "vs", the opponent's. The two panels
     are always the same width (two equal columns, as wide as the wider
     panel), and their readouts a set width (the design's 150px at the
     least), so a panel does not grow or shrink as Tools, Special
     Conditions and Energy come and go, and the row does not shift or run
     off the screen (an upright tablet's row did, by one panel's extra
     chips). A chip that does not fit wraps to the next line, and a long
     Tool name ends in an ellipsis. */
  .actives { display: grid; grid-template-columns: 1fr auto 1fr; align-items: start; gap: calc(var(--cw) * 0.2); }
  .actives :global(.readout:not(.bench-readout)) { width: max(150px, 14em); min-width: 0; }
  /* An upright tablet's row has only the screen's width, so there the
     two panels share it instead: the row spans the board, and each
     readout takes what its panel's card leaves. The panels' width then follows the screen
     alone, and the row never runs off it. */
  .actives.upright { grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr); }
  .actives.upright :global(.readout:not(.bench-readout)) { flex: 1; width: auto; }
  .actives :global(.readout .tags) { flex-wrap: wrap; row-gap: 0.3em; }
  .actives :global(.readout .tool) { min-width: 0; max-width: 100%; overflow: hidden; text-overflow: ellipsis; }
  /* The caption sits on the spot's top edge, taking no row of its own. */
  .spot { margin: 0; position: relative; --seat-c: var(--seat-p1-mat); }
  .spot.p2 { --seat-c: var(--seat-p2-mat); }
  .spot figcaption {
    position: absolute;
    bottom: 100%;
    left: 50%;
    translate: -50% 0;
    font-size: 0.8em;
    font-weight: var(--fw-ui-title);
    color: var(--seat-c);
    white-space: nowrap;
  }
  .vs { align-self: center; font-weight: 700; font-size: 1.1em; color: var(--mat-muted); }

  /* Phone (layout A): one row between the Actives and your Bench, 12px in
     from the screen's edges, on a 12px-cornered strip: the Stadium's 30px
     thumbnail (44px on touch; or its empty box) and its name, then the 44px coin and End
     turn. The play area covers the row while a card is dragged. */
  .strip.phone {
    grid-area: strip;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: 0 var(--space-3);
    padding: 6px 6px 6px var(--space-2);
    border-radius: 12px;
    background: var(--mat-strip);
    box-shadow: inset 0 0 0 1px var(--ui-border);
    font-size: var(--fs-ui-s);
  }
  .phone .stadium :global(.card.sm), .phone .stadium.empty { --w: 30px; width: var(--w); border-radius: var(--radius-xs); box-shadow: none; }
  .phone .stadium.empty { font-size: 0; }
  .phone .joined.sm { --jw: 30px; box-shadow: none; }
  /* On a touch screen the Stadium stays a fingertip wide, as every card
     on the board does; the strip loses its padding above and below, so it
     grows only from the design's 56px to the card's 61px. */
  @media (pointer: coarse) {
    .strip.phone { padding-block: 0; }
    .phone .stadium :global(.card.sm), .phone .stadium.empty { --w: var(--touch-target); }
    .phone .joined.sm { --jw: var(--touch-target); }
  }
  .phone-mid { flex: 1; min-width: 0; display: flex; flex-direction: column; justify-content: center; align-self: stretch; cursor: pointer; }
  .phone .stadium-name small { font-size: var(--fs-10); }
  .phone .stadium-name strong { font-size: var(--fs-12); }
  /* The turn, over the Stadium's name in place of its "Stadium"
     caption. */
  .phone-turn { display: flex; min-width: 0; gap: var(--space-1); font-size: var(--fs-ui-s); line-height: 1.3; }
  .phone-turn strong { overflow: hidden; text-overflow: ellipsis; }
  .phone-turn :global(.tag) { flex: none; padding: 0 0.4em; font-size: var(--fs-num-s); }
  .phone .stadium-name small { display: none; }
  .phone .controls { margin-left: auto; gap: var(--space-2); }
  .phone .buttons { flex-wrap: nowrap; gap: var(--space-2); }
  .phone .buttons :global(button) { min-height: var(--touch-target); padding: 0 var(--space-2); border-radius: var(--space-2); font-size: var(--fs-ui); }
  .phone .buttons :global(button.coin) { justify-content: center; min-width: var(--touch-target); }
  .phone .buttons :global(.coin svg) { width: 20px; height: 20px; }
  .phone .buttons :global(button.lead) { padding: 0 14px; border: 0; font: 700 var(--fs-14) var(--font-sans); }
  .phone .effects { position: absolute; top: 100%; left: var(--space-2); right: var(--space-2); z-index: 3; }
  /* The compact form: the strip's box goes (display: contents), so its
     Stadium and controls are cells of the board's grid. The Stadium,
     between the Actives, is --stad-w wide; the controls sit at the right
     of your counters, 12px in from the screen's edge, and the play area
     covers them while a card is dragged. The turn tag is in the header's
     cell. */
  .strip.phone.short { display: contents; }
  .short .stadium { grid-area: stad; align-self: center; justify-self: center; position: relative; z-index: 2; }
  .short .stadium :global(.card.sm), .short .stadium.empty { --w: var(--stad-w); }
  .short .joined.sm { --jw: var(--stad-w); }
  .short .stadium.empty { font-size: 0; box-shadow: inset 0 0 0 1px var(--mat-slot-line); }
  .short .controls { grid-area: ctrl; position: relative; z-index: 2; align-self: center; margin: 0 var(--space-3) 0 var(--space-1); }
  .short .effects { left: auto; right: 0; justify-content: flex-end; }
  .short .buttons :global(.end-icon) { display: none; }
  .short.setup .controls { justify-content: flex-end; margin: 0 var(--space-3); }
  /* Phone sideways: the controls are a column at the foot of the right
     column, the turn tag over Coin, Draw and End turn, each a fingertip
     tall and as wide as the column; 8px in from the screen's (safe
     area's) edge. */
  .sideways .controls { flex-direction: column; align-items: stretch; align-self: end; gap: var(--space-1); margin: 0 var(--space-2) 0 var(--space-1); }
  .sideways .buttons { flex-direction: column; align-items: stretch; gap: var(--space-1); }
  .sideways .side-turn { justify-content: center; font-size: var(--fs-ui-s); }
  .sideways .effects { top: auto; bottom: 100%; left: auto; right: 0; width: max-content; max-width: 40vw; }
  /* Under 420px wide the compact form's End turn is a 44px icon button,
     its label kept for screen readers, and the controls close up to 4px,
     so your five counters keep 44px beside them (down to about 352px). */
  @media (max-width: 419.98px) {
    .short:not(.sideways) .controls { margin: 0 var(--space-3) 0 0; gap: 4px; }
    .short:not(.sideways) .buttons { gap: 4px; }
    .short:not(.sideways) .buttons :global(button.end-turn) { width: var(--touch-target); min-width: var(--touch-target); padding: 0; justify-content: center; }
    .short:not(.sideways) .buttons :global(.end-icon) { display: block; width: 22px; height: 22px; }
    .short:not(.sideways) .end-label { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
  }
  @media (pointer: coarse) {
    .buttons :global(button) { min-height: var(--touch-target); }
    .buttons :global(button.coin) { justify-content: center; min-width: var(--touch-target); }
  }
  /* A tablet held upright: the Actives' row across the board, its
     captions in the room above it; the Actives a little larger than the Bench, as on the
     landscape mat. The strip below is today's bar, 12px in from the
     screen's edges, its Stadium 0.6 of a card width. */
  .actives.upright { grid-area: act; justify-self: stretch; padding-top: 1.2em; }
  .actives.upright :global(.slot.active) { --pw: calc(var(--cw) * 1.1); }
  .actives.upright :global(.card.lg) { --w: calc(var(--cw) * 1.1); }
  .strip.upright { grid-area: strip; margin: 0 var(--space-3); }
  .upright .stadium :global(.card.sm), .upright .stadium.empty { --w: max(var(--touch-target), calc(var(--cw) * 0.6)); width: var(--w); }
  .upright .joined.sm { --jw: max(var(--touch-target), calc(var(--cw) * 0.6)); }
</style>
