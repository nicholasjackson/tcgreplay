<script>
  // The banner across the top while an action waits for its target: the
  // card, what is being done and Cancel (lib/target.js). The design's Alert,
  // announced as one, edged in the primary colour.
  import { app } from '../lib/store.svelte.js';
  import { endTarget } from '../lib/target.js';
  import * as Alert from '$lib/components/ui/alert/index.js';
  import { Button } from '$lib/components/ui/button/index.js';
  import Card from './Card.svelte';

  const t = $derived(app.target);
</script>

{#if t}
  <!-- .target-banner is what lib/target.js lets a click through to. -->
  <Alert.Root class="target-banner" aria-label="Choose a target">
    {#if t.card}<Card card={t.card} size="xs" draggable={false} lift={false} />{/if}
    <div class="text">
      <Alert.Title class="prompt">{t.prompt}</Alert.Title>
      <Alert.Description class="hint">{t.hint}</Alert.Description>
    </div>
    <Button variant="outline" class="cancel" onclick={endTarget}>Cancel</Button>
  </Alert.Root>
{/if}

<style>
  /* A raised bar at the top centre: the card, the action and what to tap,
     and Cancel. The Alert is a ui component, so its rules are global under
     .target-banner; plain CSS outranks its layered Tailwind classes. */
  :global {
    .target-banner {
      position: fixed;
      top: var(--space-2);
      left: 50%;
      translate: -50% 0;
      width: min(560px, calc(100vw - 2 * var(--space-2)));
      z-index: 35;
      display: flex;
      align-items: center;
      gap: var(--space-3);
      padding: var(--space-2) var(--space-2) var(--space-2) var(--space-3);
      border-radius: var(--radius-l);
      border-left: 4px solid var(--ui-primary);
      font-family: var(--font-sans);
      box-shadow: var(--shadow-menu);
    }
    .target-banner .card { --cw: 34px; filter: none; opacity: 1; }
    .target-banner .text { display: flex; flex-direction: column; gap: 2px; flex: 1; min-width: 0; line-height: 1.3; }
    .target-banner .prompt { font: var(--fw-ui-title) var(--fs-ui-title)/var(--lh-ui-title) var(--font-sans); }
    .target-banner .hint { font-size: var(--fs-13); color: var(--ui-muted-foreground); }
    .target-banner .cancel { flex: none; height: auto; min-height: var(--touch-target); padding: 0 var(--space-4); font: 600 var(--fs-14) var(--font-sans); }
  }
</style>
