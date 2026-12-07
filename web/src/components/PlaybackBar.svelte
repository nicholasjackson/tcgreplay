<script>
  // The playback controls: previous step, play or pause, next step, the
  // board's position, a scrubber coloured by whose turn each stretch is,
  // the speed and Go live. where places them: 'side' heads the timeline
  // beside the board (one row over the scrubber), 'dock' is the docked timeline's one
  // control row, and 'overlay' floats over the board while the timeline is
  // hidden or a phone's sheet, showing only during a replay or held moves.
  // An autoplay of the assistant's moves can be paused and skipped, not
  // stepped or scrubbed. The controls are ui components: a button group,
  // a Slider whose track draws the stretches, a Select and a Switch.
  import { app } from '../lib/store.svelte.js';
  import { goLive, heldMoves, playOrPause, seekEvent, setAutoplay, setSpeed, speeds, stepBy } from '../lib/playback.svelte.js';
  import { groupTurns } from '../lib/timeline.js';
  import * as ButtonGroup from '$lib/components/ui/button-group/index.js';
  import * as Select from '$lib/components/ui/select/index.js';
  import { Button } from '$lib/components/ui/button/index.js';
  import { Slider } from '$lib/components/ui/slider/index.js';
  import { Switch } from '$lib/components/ui/switch/index.js';
  import { Label } from '$lib/components/ui/label/index.js';
  import SkipBackIcon from '@lucide/svelte/icons/skip-back';
  import SkipForwardIcon from '@lucide/svelte/icons/skip-forward';
  import PlayIcon from '@lucide/svelte/icons/play';
  import PauseIcon from '@lucide/svelte/icons/pause';

  let { where = 'overlay' } = $props();
  const uid = $props.id();

  const r = $derived(app.replay);
  const held = $derived(app.held ? heldMoves() : 0);
  const head = $derived(app.snap?.head ?? 0);
  const at = $derived(app.viewHead);
  const live = $derived(!r && !app.held);
  const current = $derived(r && r.index >= 0 ? r.steps[r.index] : null);
  const turns = $derived(groupTurns(app.snap?.log || []));
  const touch = $derived(app.layout === 'tablet');

  // The scrubber's stops (the events it can move to, in order) and its
  // stretches, one per player's half, as long as the half has events:
  // played ones in the player's colour, the one the board is in split into
  // played (primary) and still ahead, and the rest ahead. Setup, often a
  // hundred events of dealing, is shortened to about one half's length,
  // stopping at evenly spaced events and always its last.
  const scrub = $derived.by(() => {
    const halves = turns.flatMap((t) => t.halves);
    const later = halves.filter((h) => h.seat);
    const avg = later.length ? Math.round(later.reduce((n, h) => n + h.lines.length, 0) / later.length) : 8;
    const stops = [];
    const stretches = [];
    for (const h of halves) {
      let ids = h.lines.map((l) => l.id);
      if (!h.seat && ids.length > avg) {
        const k = Math.max(2, avg);
        ids = Array.from({ length: k }, (_, j) => ids[Math.round((j * (ids.length - 1)) / (k - 1))]);
      }
      stops.push(...ids);
      const played = ids.filter((id) => id <= at).length;
      const kind = h.seat || 'setup';
      if (played === ids.length) stretches.push({ kind, n: ids.length });
      else if (played === 0) stretches.push({ kind: 'ahead', n: ids.length });
      else stretches.push({ kind: 'now', n: played }, { kind: 'ahead', n: ids.length - played });
    }
    return { stops, stretches, index: Math.max(0, stops.findLastIndex((id) => id <= at)) };
  });

  // The turn the step is in, counting both players, and whose half it is.
  function turnOf(board) {
    if (!board.turn) return 'Setup';
    const name = board.sides?.[board.current]?.name || (board.current === app.human ? 'You' : app.assistant);
    return `T${board.turn} · ${name}`;
  }
  // moving is set while a person moves the scrubber. The Slider also
  // reports a change when it clamps its value as the board grows (the
  // value and max update apart): that must not leave the live board.
  let moving = false;
</script>

<!-- The stretches, drawn inside the slider's track in place of its range. -->
{#snippet stretches()}
  <span class="stretches" aria-hidden="true">
    {#each scrub.stretches as s, i (i)}<span class="s-{s.kind}" style:flex-grow={s.n}></span>{/each}
  </span>
{/snippet}

{#snippet scrubber()}
  <Slider
    type="single"
    class="scrub"
    min={0}
    max={Math.max(0, scrub.stops.length - 1)}
    step={1}
    value={scrub.index}
    disabled={r?.auto || scrub.stops.length < 2}
    track={stretches}
    thumbProps={{ 'aria-label': 'Position', 'aria-valuetext': `#${at} of ${head}` }}
    onpointerdown={() => (moving = true)}
    onkeydown={() => (moving = true)}
    onValueChange={(v) => moving && seekEvent(scrub.stops[v], false)}
    onValueCommit={(v) => {
      moving = false;
      seekEvent(scrub.stops[v], true);
    }}
  />
{/snippet}

{#snippet speed()}
  <Select.Root type="single" value={String(app.replaySpeed)} onValueChange={(v) => setSpeed(Number(v))} items={speeds.map((s) => ({ value: String(s), label: `${s}×` }))}>
    <Select.Trigger class="speed" aria-label="Speed" title="Playback speed">
      <span data-slot="select-value">{app.replaySpeed}×</span>
    </Select.Trigger>
    <Select.Content class="speed-list">
      {#each speeds as s (s)}
        <Select.Item value={String(s)} label="{s}×" class="font-(family-name:--font-mono)" />
      {/each}
    </Select.Content>
  </Select.Root>
{/snippet}

{#snippet goLiveButton()}
  {#if r?.auto}
    <Button variant="outline" size="sm" class="go-live" onclick={goLive} title="Show the result without playing the rest">Skip to end</Button>
  {:else}
    <Button variant="outline" size="sm" class="go-live" onclick={goLive} disabled={live} title={app.held ? 'Show the result without playing' : 'Back to the latest position'}>Go live</Button>
  {/if}
{/snippet}

{#if where !== 'overlay' || r || held}
  <div class={['bar', where, where === 'overlay' && 'bg-card border border-border rounded-lg shadow']} role="toolbar" aria-label="Playback">
    <div class="row">
      <ButtonGroup.Root class="play-steps">
        <Button variant="outline" size="icon" class="step" onclick={() => stepBy(-1)} disabled={r?.auto || (!r && at <= 0)} title="Previous step" aria-label="Previous step">
          <SkipBackIcon aria-hidden="true" />
        </Button>
        {#if r?.playing}
          <Button size="icon" class="step play" onclick={playOrPause} title="Pause" aria-label="Pause">
            <PauseIcon class="solid" aria-hidden="true" />
          </Button>
        {:else}
          <Button size="icon" class="step play" onclick={playOrPause} disabled={!app.snap} title={app.held && !r ? 'Play the new moves' : 'Play'} aria-label="Play">
            <PlayIcon class="solid" aria-hidden="true" />
          </Button>
        {/if}
        <Button
          variant="outline"
          size="icon"
          class="step"
          onclick={() => stepBy(1)}
          disabled={r ? r.auto || r.index >= r.steps.length - 1 : !app.held}
          title="Next step"
          aria-label="Next step"
        >
          <SkipForwardIcon aria-hidden="true" />
        </Button>
      </ButtonGroup.Root>
      <span class="pos" data-pos={at} title={current ? turnOf(current.board) : ''}>#{at} <span class="of">/ {head}</span></span>
      {#if where === 'overlay' && current}<span class="turn">{turnOf(current.board)}</span>{/if}
      {#if where === 'dock' || where === 'overlay'}{@render scrubber()}{:else}<span class="push"></span>{/if}
      {@render speed()}
      <!-- A touch screen's timeline beside the board drops Go live while
           the board is live, where it has nothing to do. -->
      {#if !(where === 'side' && touch && live)}{@render goLiveButton()}{/if}
    </div>
    {#if where === 'side'}
      <!-- Beside the board the scrubber runs under the controls. -->
      {@render scrubber()}
    {/if}
    {#if r?.auto}
      <div class="row msg">{app.assistant} is playing</div>
    {:else if held && !r}
      <div class="row msg">
        <span>{held} new {held === 1 ? 'move' : 'moves'} from {app.assistant}</span>
        <span class="auto" title="Play the assistant's moves as they arrive">
          <Switch id="{uid}-autoplay" checked={app.autoplay} onCheckedChange={setAutoplay} />
          <Label for="{uid}-autoplay">Autoplay</Label>
        </span>
      </div>
    {/if}
  </div>
{/if}

<style>
  /* App.svelte places the bar: atop the timeline, or over the board with
     the caption below it (the overlay a card: bg-card, border, rounded,
     shadow). The controls are ui components, so their sizes are set
     through :global (plain CSS outranks their layered Tailwind classes);
     with a mouse they keep the sizes the hand-built bar had
     (mouse-sizes.spec.js). */
  .bar {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    color: var(--ui-foreground);
    font-size: var(--fs-ui);
  }
  .bar.side { gap: 10px; padding: var(--space-3) 14px; border-bottom: 1px solid var(--ui-border); }
  .bar.dock { flex: 1; min-width: 0; }
  .bar.overlay { padding: var(--space-2) var(--space-3); max-width: calc(100vw - 32px); }
  .row { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; min-width: 0; }
  .bar.side .row, .bar.dock .row { flex-wrap: nowrap; }
  .push { flex: 1; }
  /* Previous step, Play or Pause and Next step: one group, 36px square
     (34px docked), Play 44px wide and filled. */
  .bar :global(.play-steps) { flex: none; }
  .bar :global(.step) { width: 36px; height: 36px; padding: 0; }
  .bar.dock :global(.step) { width: 34px; height: 34px; }
  .bar :global(.step.play) { width: 44px; }
  .bar :global(.step svg) { width: 16px; height: 16px; }
  .bar :global(.step svg.solid) { fill: currentColor; stroke: none; }
  /* Go live (or Skip to end): a small outlined button, a word in muted. */
  .bar :global(.go-live) {
    height: 30px;
    padding: 0 10px;
    color: var(--ui-muted-foreground);
    font: 600 var(--fs-12) var(--font-sans);
    white-space: nowrap;
  }
  .pos { margin-left: var(--space-1); font: var(--fw-num) var(--fs-num) var(--font-mono); white-space: nowrap; font-variant-numeric: tabular-nums; }
  .of { color: var(--ui-muted-foreground); font-weight: 500; white-space: nowrap; }
  .turn { color: var(--ui-muted-foreground); white-space: nowrap; }
  /* The scrubber: a Slider whose track holds the stretches in place of its
     range. Beside the board it is a bar of its own under the controls,
     8px to the eye with a taller strip to press. */
  .bar :global(.scrub) { flex: 1; width: auto; min-width: 80px; height: 30px; cursor: pointer; }
  .bar.side :global(.scrub) { flex: none; width: 100%; height: 20px; margin-block: -6px; }
  .bar.dock :global(.scrub) { margin-inline: var(--space-2); }
  .bar.overlay :global(.scrub) { flex: 1 1 160px; }
  .bar :global(.scrub[data-disabled]) { cursor: default; }
  .bar :global(.scrub [data-slot='slider-track']) { height: 8px; background: transparent; border-radius: 0; overflow: visible; }
  .bar.dock :global(.scrub [data-slot='slider-track']) { height: 10px; }
  .bar :global(.scrub [data-slot='slider-range']) { display: none; }
  .stretches { position: absolute; inset: 0; display: flex; gap: 2px; pointer-events: none; }
  .stretches span { flex-basis: 0; min-width: 2px; border-radius: 2px; }
  .s-p1 { background: var(--scrub-p1); }
  .s-p2 { background: var(--scrub-p2); }
  .s-setup { background: var(--scrub-setup); }
  .s-now { background: var(--ui-primary); }
  .s-ahead { background: var(--ui-border); }
  /* The speed: a Select drawn as the design's "1×" button, no chevron,
     as wide as its widest choice ("0.5×"). */
  .bar :global(.speed) {
    flex: none;
    justify-content: center;
    width: 48px;
    height: 30px;
    padding: 0 9px;
    font: 600 var(--fs-12) var(--font-mono);
  }
  .bar :global(.speed > svg) { display: none; }
  .msg { color: var(--ui-muted-foreground); font-weight: 600; }
  .auto { display: flex; align-items: center; gap: var(--space-2); cursor: pointer; }
  .auto :global(label) { font: 400 var(--fs-ui) var(--font-sans); color: var(--ui-muted-foreground); cursor: pointer; }
  /* On a touch screen every control is a fingertip's 44px. */
  @media (pointer: coarse) {
    .bar :global(.step), .bar.dock :global(.step) { width: var(--touch-target); height: var(--touch-target); }
    .bar :global(.step.play) { width: 52px; }
    .bar :global(.go-live) { min-width: var(--touch-target); height: var(--touch-target); }
    .bar :global(.speed) { min-width: var(--touch-target); height: var(--touch-target); }
    .bar :global(.scrub) { height: var(--touch-target); }
    /* Beside the board the bar stays 10px to the eye; the strip and the
       thumb (44px, the Slider's own) reach past it. */
    .bar.side :global(.scrub) { height: var(--touch-target); margin-block: -17px; }
    .bar.side :global(.scrub [data-slot='slider-track']) { height: 10px; }
    /* The touch column (362px): the position wraps under its total only if it must. */
    .bar.side .pos { flex: 1; min-width: 0; white-space: normal; }
    .auto { min-height: var(--touch-target); }
  }
</style>
