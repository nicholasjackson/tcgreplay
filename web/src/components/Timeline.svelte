<script>
  // Every event on the current branch, grouped by turn and then by whose
  // half of the turn it is, with annotations. A turn counts both players:
  // turn 3 is each player's third turn. One heading per player's half
  // ("T4 · Bob"), and setup's; each half and each line can be rewound to
  // (on a branch of its own) or played from. With rail,
  // a list of the turns beside the lines jumps to any player's half and
  // shows the prizes left after each turn (the docked timeline). The lines
  // scroll in a ScrollArea whose viewport keeps the .timeline class.
  import { app } from '../lib/store.svelte.js';
  import { act } from '../lib/ws.js';
  import { startReplay } from '../lib/playback.svelte.js';
  import { groupTurns, prizeScores, startOf } from '../lib/timeline.js';
  import * as ScrollArea from '$lib/components/ui/scroll-area/index.js';
  import { Badge } from '$lib/components/ui/badge/index.js';
  import { Button } from '$lib/components/ui/button/index.js';
  import PlayIcon from '@lucide/svelte/icons/play';
  import RotateCcwIcon from '@lucide/svelte/icons/rotate-ccw';
  import PencilIcon from '@lucide/svelte/icons/pencil';

  let { rail = false } = $props();
  // bare drops the per-line and heading buttons, as the design has the
  // docked timeline and a touch screen's timeline beside the board: there
  // tapping a line or a heading shows its Play and Rewind (and, docked, the
  // turn list rewinds each half). A phone's sheet keeps the buttons.
  const bare = $derived(rail || app.layout === 'tablet');
  let picked = $state(null);
  const pick = (id) => (picked = picked === id ? null : id);

  // list is the ScrollArea's viewport, the element that scrolls.
  let list = $state(null);
  const log = $derived(app.snap?.log || []);
  const lastId = $derived(log.at(-1)?.id);
  const turns = $derived(groupTurns(log));
  const halves = $derived(turns.flatMap((t) => t.halves));
  const scores = $derived(prizeScores(turns));
  const nameOf = (seat) => app.snap?.board?.sides?.[seat]?.name || (seat === app.human ? 'You' : app.assistant);
  // whose names a player's turn in a label: "your" or "Bob's".
  const whose = (seat) => (seat === app.human ? 'your' : `${nameOf(seat)}'s`);
  // jump rewinds to just after an event on a branch of its own; the branch
  // left behind keeps its head (switch back in the branch picker).
  function jump(event, name) {
    act('rewind', { event, name });
  }
  // playFrom replays from just before event id (the previous line) to the
  // end of the branch.
  function playFrom(id) {
    const i = log.findIndex((l) => l.id === id);
    startReplay(i > 0 ? log[i - 1].id : 0);
  }
  // A turn's or a half's Play replays from its start, the position its
  // Rewind goes to.
  const playStart = (h) => startReplay(startOf(h));
  const rewindHalf = (h) => jump(startOf(h), `turn-${h.turn}-${h.seat}`);
  // The move on the board during a replay, and whether a line is still
  // ahead of the board (held or not yet replayed).
  const step = $derived(app.replay && app.replay.index >= 0 ? app.replay.steps[app.replay.index] : null);
  const ahead = (id) => (app.replay || app.held) && id > app.viewHead;
  // The turn the board is in, lit in the turn list.
  const nowTurn = $derived(log.findLast((l) => l.id <= app.viewHead)?.turn ?? 0);
  // Keep the move being replayed in view.
  $effect(() => {
    if (step) queueMicrotask(() => list?.querySelector('.line.now')?.scrollIntoView({ block: 'nearest', behavior: 'smooth' }));
  });

  let seen = 0;
  let fresh = $state(0);

  $effect(() => {
    const last = log.at(-1)?.id ?? 0;
    if (last !== seen) {
      fresh = seen;
      seen = last;
      queueMicrotask(() => list?.scrollTo({ top: list.scrollHeight, behavior: 'smooth' }));
    }
  });
</script>

<!-- A half's heading: the turn in a badge (or Setup), the player's dot and
     name; then its Rewind and Play. -->
{#snippet headWords(h)}
  {#if h.seat}
    <Badge variant="secondary" class="tag">T{h.turn}</Badge>
    <span class="dot seat-{h.seat}"></span>
    <span class="title">{nameOf(h.seat)}</span>
  {:else}
    <Badge variant="secondary" class="tag">Setup</Badge>
    <span class="title"></span>
  {/if}
{/snippet}
{#snippet headButtons(h)}
  {#if h.seat}
    {@render rewindButton(`Rewind to the start of ${whose(h.seat)} turn ${h.turn}`, "Rewind to the start of this player's turn", () => rewindHalf(h))}
    {@render playButton(`Play from the start of ${whose(h.seat)} turn ${h.turn}`, "Play from the start of this player's turn", () => playStart(h))}
  {:else}
    {@render rewindButton('Rewind to the end of setup', 'Rewind to the end of setup', () => jump(startOf(h), 'setup'))}
    {@render playButton('Play from the end of setup', 'Play from the end of setup', () => playStart(h))}
  {/if}
{/snippet}

<!-- A heading's or a picked line's Rewind and Play: an icon and one word. -->
{#snippet rewindButton(label, title, onclick)}
  <Button variant="ghost" size="sm" class="tl-btn" {onclick} aria-label={label} {title}><RotateCcwIcon aria-hidden="true" />Rewind</Button>
{/snippet}
{#snippet playButton(label, title, onclick)}
  <Button variant="ghost" size="sm" class="tl-btn" {onclick} aria-label={label} {title}><PlayIcon class="solid" aria-hidden="true" />Play</Button>
{/snippet}

{#if rail}
  <nav class="rail" aria-label="Turns">
    {#each turns as t (t.turn)}
      {@const s = scores.get(t.turn)}
      <div class="turn-row" class:current={t.turn === nowTurn}>
        <span class="turn-label">{t.turn === 0 ? 'Setup' : `T${t.turn}`}</span>
        <span class="score" aria-label="Prizes left after {t.turn === 0 ? 'setup' : `turn ${t.turn}`}: {nameOf('p1')} {s.p1}, {nameOf('p2')} {s.p2}">{s.p1}–{s.p2}</span>
        {#each t.halves as h (h.seat)}
          {#if h.seat}
            <Button variant="ghost" size="icon-xs" onclick={() => rewindHalf(h)} aria-label="Rewind to {whose(h.seat)} turn {h.turn}" title="Rewind to {whose(h.seat)} turn {h.turn}">
              <span class="dot seat-{h.seat}"></span>
            </Button>
          {/if}
        {/each}
      </div>
    {/each}
  </nav>
{/if}

<ScrollArea.Root class="tl-scroll" viewportClass="timeline" bind:viewportRef={list}>
  <div class="lines" class:bare>
    {#each halves as h (h.lines[0].id)}
      <!-- One section per player's half of a turn (and one for setup), so
           each heading sticks only while its half is in view and the next
           heading pushes it out instead of piling on. -->
      <section>
        <h3>
          {#if bare}
            <!-- Without heading buttons (as for lines), tapping the heading
                 shows its Rewind and Play. -->
            {@const hk = h.seat ? `${h.turn}-${h.seat}` : 'setup'}
            <Button variant="ghost" class="tap hrow" aria-expanded={picked === hk} onclick={() => pick(hk)}>
              {@render headWords(h)}
            </Button>
            {#if picked === hk}{@render headButtons(h)}{/if}
          {:else}
            {@render headWords(h)}
            {@render headButtons(h)}
          {/if}
        </h3>
        {#each h.lines as l (l.id)}
          <div
            class="line seat-{l.seat}"
            class:fresh={fresh && l.id > fresh}
            class:ahead={ahead(l.id)}
            class:now={step && l.id >= step.first && l.id <= step.last}
            class:picked={bare && picked === l.id}
          >
            {#if bare}
              <!-- Without per-line buttons (a touch screen beside the board,
                   or docked below), tapping a line shows its Play and Rewind,
                   the half headings' buttons: an icon and one word. The row
                   is a line, not a control of its own. -->
              <Button variant="ghost" class="tap row" aria-expanded={picked === l.id} onclick={() => pick(l.id)}>
                <span class="id">#{l.id}</span>
                <span class="words">
                  {#if l.label}<span class="label">{l.label}</span>{/if}
                  <span class="text">{l.text}</span>
                </span>
              </Button>
              {#if picked === l.id}
                <div class="line-acts">
                  {@render playButton(`Play from #${l.id}`, 'Play from here', () => playFrom(l.id))}
                  {#if l.id !== lastId}
                    {@render rewindButton(`Rewind to just after #${l.id}`, 'Rewind to here', () => jump(l.id))}
                  {/if}
                </div>
              {/if}
            {:else}
              <div class="row">
                <span class="acts">
                  <Button variant="ghost" size="icon-xs" onclick={() => playFrom(l.id)} aria-label="Play from #{l.id}" title="Play from here"><PlayIcon class="solid" aria-hidden="true" /></Button>
                  <!-- Rewinding to just after the last event would change nothing. -->
                  {#if l.id !== lastId}
                    <Button variant="ghost" size="icon-xs" onclick={() => jump(l.id)} aria-label="Rewind to just after #{l.id}" title="Rewind to here"><RotateCcwIcon aria-hidden="true" /></Button>
                  {/if}
                </span>
                <span class="id">#{l.id}</span>
                <span class="words">
                  {#if l.label}<span class="label">{l.label}</span>{/if}
                  <span class="text">{l.text}</span>
                </span>
              </div>
            {/if}
            {#each l.annotations || [] as a}
              <div class="note">
                <PencilIcon aria-hidden="true" />
                <span>{a}</span>
              </div>
            {/each}
          </div>
        {/each}
      </section>
    {:else}
      <p class="empty">No events yet.</p>
    {/each}
  </div>
</ScrollArea.Root>

<style>
  /* The ScrollArea fills what the panel's heading leaves; its viewport
     (.timeline) scrolls. Text keeps the design's 13px up to 1920px wide
     and grows a little above it, to 1.15 times at 3840px (--fs-grow-*,
     app.css). The buttons are ui components, so their sizes are set
     through :global (plain CSS outranks their layered Tailwind classes);
     with a mouse they keep the sizes the hand-built ones had
     (mouse-sizes.spec.js). */
  /* The viewport is sized by flex, not its 100% height, so it scrolls
     wherever the panel's height comes from (a grid row, or only a
     max-height). The scrollbar is positioned over it. */
  :global(.tl-scroll) { flex: 1; min-width: 0; min-height: 0; display: flex; flex-direction: column; }
  :global(.tl-scroll > .timeline) { flex: 1; min-height: 0; height: auto; font-size: var(--fs-grow-13); line-height: 1.4; }
  .lines { padding: 0 0 40px; }
  .dot { width: 8px; height: 8px; flex: none; border-radius: 50%; }
  .dot.seat-p1 { background: var(--seat-p1); }
  .dot.seat-p2 { background: var(--seat-p2); }
  /* A half's heading: the turn in a mono badge, the player's dot and name
     in muted, then its Rewind and Play. */
  h3 {
    position: sticky;
    top: 0;
    z-index: 2; /* lines are positioned too; keep the heading above them */
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: 0;
    padding: 10px 10px var(--space-1) 14px;
    background: var(--ui-card);
    font-size: var(--fs-grow-12);
    font-weight: 600;
    color: var(--ui-muted-foreground);
  }
  .bare h3 { padding-block: 10px 6px; }
  h3 :global(.tag) { height: auto; padding: 1px 6px; font: 600 1em var(--font-mono); }
  .title { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  /* Without per-line buttons, a line's row and a heading's words are ghost
     Buttons that read as the line: its text, not a button's look. The
     Button is a ui component, so these rules are global, under .bare. */
  .bare :global(.tap) {
    display: flex;
    align-items: center;
    justify-content: flex-start;
    gap: var(--space-2);
    width: 100%;
    height: auto;
    padding: 0;
    border: 0;
    border-radius: var(--radius-xs);
    background: none;
    color: inherit;
    font: inherit;
    text-align: left;
    white-space: normal;
    user-select: auto;
    cursor: pointer;
    transition: none;
    translate: none;
    box-shadow: none;
  }
  .bare :global(.tap:focus-visible) { outline: 2px solid var(--ui-ring); outline-offset: 1px; }
  .bare :global(.hrow) { flex: 1; min-width: 0; }
  @media (pointer: coarse) {
    .bare :global(.tap) { min-height: var(--touch-target); }
  }
  /* A heading's or a picked line's Rewind and Play: 26px tall, an icon
     and a word at the line's small size. */
  h3 :global(.tl-btn), .line-acts :global(.tl-btn) {
    gap: var(--space-1);
    height: 26px;
    padding: 0 var(--space-2);
    font: 500 var(--fs-grow-11) var(--font-sans);
    white-space: nowrap;
  }
  h3 :global(.tl-btn svg), .line-acts :global(.tl-btn svg) { width: 1em; height: 1em; }
  .lines :global(svg.solid) { fill: currentColor; stroke: none; }
  h3 :global(.tl-btn svg.solid), .line-acts :global(.tl-btn svg.solid) { width: 0.85em; height: 0.85em; }
  /* A line: its play and rewind first, then its number and its text. */
  .line { padding: var(--space-1) 14px var(--space-1) 6px; }
  .bare .line { padding-left: 14px; }
  .line.fresh { background: var(--ui-accent); }
  .line:hover { background: var(--ui-accent); }
  .line.now { background: var(--current); }
  .line.ahead { opacity: 0.5; }
  .row { display: flex; align-items: center; gap: var(--space-2); }
  /* A line's Play and Rewind: 24px icon buttons in muted. */
  .acts { flex: none; display: flex; gap: 2px; align-self: flex-start; width: 50px; }
  .acts :global(button) { width: 24px; height: 24px; padding: 0; color: var(--ui-muted-foreground); font-size: var(--fs-grow-11); }
  .acts :global(button:hover) { background: var(--ui-muted); color: var(--ui-foreground); }
  .line.now .acts :global(button) { background: var(--ui-card); color: var(--ui-foreground); }
  .id { flex: none; width: 34px; color: var(--ui-muted-foreground); font: 500 var(--fs-grow-11) var(--font-mono); font-variant-numeric: tabular-nums; }
  .words { min-width: 0; overflow-wrap: anywhere; color: var(--ui-foreground); }
  .label { font-weight: 600; margin-right: 4px; }
  .label::after { content: ':'; }
  /* A picked line's Play and Rewind, under its text. */
  .line-acts { display: flex; flex-wrap: wrap; gap: var(--space-2); margin: var(--space-1) 0 2px calc(34px + var(--space-2)); }
  .note {
    display: flex;
    gap: var(--space-2);
    margin: var(--space-1) 0 2px calc(50px + 34px + 2 * var(--space-2));
    padding: var(--space-2) 10px;
    background: var(--note-bg);
    border: 1px solid var(--note-line);
    border-radius: var(--radius-s);
    color: var(--note-ink);
    line-height: 1.45;
  }
  .bare .note { margin-left: calc(34px + var(--space-2)); }
  .note :global(svg) { width: 1em; height: 1em; flex: none; margin-top: 0.15em; color: var(--ui-primary); }
  .empty { color: var(--ui-muted-foreground); padding: 0 var(--space-3); }

  /* The docked timeline's turn list: a row per turn with its prizes left
     and a rewind per player's half (its dot), in play order. */
  .rail {
    flex: none;
    width: 200px;
    overflow-y: auto;
    padding: var(--space-2);
    border-right: 1px solid var(--ui-border);
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .turn-row { display: flex; align-items: center; gap: 6px; padding: 6px var(--space-2); border-radius: var(--radius-s); }
  .turn-row.current { background: var(--current); }
  .turn-label { flex: 1; font: 600 var(--fs-13) var(--font-mono); color: var(--ui-muted-foreground); }
  .turn-row.current .turn-label { color: var(--ui-foreground); }
  .score { font: 500 var(--fs-11) var(--font-mono); color: var(--ui-muted-foreground); font-variant-numeric: tabular-nums; }
  .turn-row :global(button) { width: 26px; height: 24px; padding: 0; }

  /* On a touch screen every button is a fingertip's 44px, and every line
     at least as tall. */
  @media (pointer: coarse) {
    .acts { width: calc(2 * var(--touch-target) + 2px); }
    .acts :global(button) { width: var(--touch-target); height: var(--touch-target); }
    .note { margin-left: calc(2 * var(--touch-target) + 2px + 34px + 2 * var(--space-2)); }
    .bare .note { margin-left: calc(34px + var(--space-2)); }
    h3 :global(.tl-btn), .line-acts :global(.tl-btn) { min-height: var(--touch-target); min-width: var(--touch-target); }
    .turn-row :global(button) { width: var(--touch-target); height: var(--touch-target); }
  }
</style>
