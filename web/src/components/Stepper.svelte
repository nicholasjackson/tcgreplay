<script>
  // A number set without a dialog: a button group of −step, the value (a
  // field to type in) and +step, then any quick additions in a second
  // group. children adds buttons of the caller's own.
  import * as ButtonGroup from '$lib/components/ui/button-group/index.js';
  import { Button } from '$lib/components/ui/button/index.js';
  import { Input } from '$lib/components/ui/input/index.js';

  let { value, step = 10, quick = [], min = 0, max = Infinity, label, set, children } = $props();

  const clamp = (v) => Math.min(max, Math.max(min, v));
  function typed(ev) {
    const v = parseInt(ev.target.value, 10);
    if (Number.isFinite(v)) set(clamp(v));
    else ev.target.value = value;
  }
</script>

<div class="stepper">
  <ButtonGroup.Root class="steps">
    <Button variant="outline" onclick={() => set(clamp(value - step))} disabled={value <= min}>−{step}</Button>
    <Input inputmode="numeric" {value} aria-label={label} class="font-mono text-center" onchange={typed} onkeydown={(ev) => ev.key === 'Enter' && ev.currentTarget.blur()} />
    <Button variant="outline" onclick={() => set(clamp(value + step))} disabled={value >= max}>+{step}</Button>
  </ButtonGroup.Root>
  {#if quick.length}
    <span class="sp" aria-hidden="true"></span>
    <ButtonGroup.Root class="quick">
      {#each quick as q (q)}
        <Button variant="outline" onclick={() => set(clamp(value + q))} disabled={value >= max}>+{q}</Button>
      {/each}
    </ButtonGroup.Root>
  {/if}
  {@render children?.()}
</div>

<style>
  /* Numbers in mono. The buttons and field are ui components, so their
     sizes are set through :global; plain CSS here outranks the
     components' Tailwind classes, which sit in a layer. */
  .stepper { display: flex; align-items: center; gap: var(--space-2); padding: 0 var(--space-4); flex-wrap: wrap; }
  .sp { width: var(--space-1); }
  .stepper :global(button) {
    height: auto;
    min-height: var(--touch-target);
    min-width: 52px;
    padding: 0 var(--space-3);
    font: 600 var(--fs-15) var(--font-mono);
    white-space: nowrap;
    flex: none;
  }
  .stepper :global(input) {
    width: 88px;
    height: auto;
    min-height: var(--touch-target);
    flex: none;
    font: 600 var(--fs-18) var(--font-mono);
  }
</style>
