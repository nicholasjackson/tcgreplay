<script>
  // An attack, set up in the sheet: its printed damage, Weakness (×2) and
  // Resistance (−30) toggled on top of it, a target (the opponent's Active
  // unless one is tapped on the board), a note when the damage is enough to
  // Knock the target Out, and one button that says what will happen.
  // Without attack data the player names the attack.
  import { app } from '../lib/store.svelte.js';
  import { findCard, hpLeft, ownStacks, seatArgs } from '../lib/actions.js';
  import { startTarget } from '../lib/target.js';
  import { act } from '../lib/ws.js';
  import * as ToggleGroup from '$lib/components/ui/toggle-group/index.js';
  import * as Item from '$lib/components/ui/item/index.js';
  import { Badge } from '$lib/components/ui/badge/index.js';
  import { Button } from '$lib/components/ui/button/index.js';
  import { Input } from '$lib/components/ui/input/index.js';
  import { Label } from '$lib/components/ui/label/index.js';
  import Stepper from './Stepper.svelte';
  import Card from './Card.svelte';

  let { seat, attack = null, card, close } = $props();

  const opp = $derived(seat === 'p1' ? 'p2' : 'p1');
  let name = $state(attack?.name ?? '');
  // base is the stepper's damage; Weakness doubles it, then Resistance
  // takes 30 off, never below 0. damage is what the attack deals.
  let base = $state(parseInt(attack?.damage, 10) || 0);
  let weak = $state(false);
  let resist = $state(false);
  const damage = $derived(Math.max(0, (weak ? base * 2 : base) - (resist ? 30 : 0)));
  // svelte-ignore state_referenced_locally
  let target = $state(`${opp}:active`);
  const candidates = $derived(ownStacks(opp));
  const chosen = $derived(candidates.find((c) => c.spec === target));
  const left = $derived(hpLeft(chosen?.stack));
  const where = $derived(target.endsWith(':active') ? 'Active' : `Bench ${Number(target.split(':')[2]) + 1}`);
  const oppName = $derived(app.board?.sides[opp]?.name || opp);
  // place is where the target is and, when known, its HP left.
  const place = $derived(`${oppName}'s ${where}${left === null ? '' : ` · ${Math.max(left, 0)} HP left`}`);
  // The cost dots of the attack's Energy, as on the menu.
  const cost = $derived((attack?.cost || []).map((c) => c.toLowerCase()));

  // change hides the sheet while the target is tapped on the board, then
  // brings it back with the choice.
  function change() {
    app.sheet.hidden = true;
    startTarget({
      prompt: `Target for ${name || 'the attack'}`,
      hint: "Tap one of your opponent's Pokémon",
      card,
      candidates,
      run: (spec) => (target = spec),
      done: () => app.sheet && (app.sheet.hidden = false),
    });
  }
  // mods is the toggle group's value: which of Weakness and Resistance
  // are on.
  const mods = $derived([...(weak ? ['weak'] : []), ...(resist ? ['resist'] : [])]);
  function setMods(on) {
    weak = on.includes('weak');
    resist = on.includes('resist');
  }
  // confirm reads the panel before closing the menu, which unmounts it.
  function confirm() {
    const args = { name: name.trim(), damage, target, ...seatArgs(seat) };
    close();
    act('attack', args);
  }
</script>

<div class="attack">
  {#if attack}
    <div class="ahead">
      <div class="aname">
        {#if cost.length}<span class="cost" aria-hidden="true">{#each cost as c, i (i)}<i class="dot" data-e={c}></i>{/each}</span>{/if}
        <h2>{attack.name}</h2>
        {#if attack.damage}<Badge variant="secondary" class="printed font-mono">{attack.damage}</Badge>{/if}
      </div>
      {#if attack.effect}<p class="effect">{attack.effect}</p>{/if}
    </div>
  {:else}
    <div class="name">
      <Label for="attack-name">Attack name</Label>
      <Input id="attack-name" bind:value={name} placeholder="e.g. Aura Sphere" />
    </div>
  {/if}

  <section class="sec" role="group" aria-label="Damage">
    <div class="label">Damage</div>
    <div class="dmg">
      <Stepper value={base} label="Attack damage" set={(v) => (base = v)} />
      <ToggleGroup.Root type="multiple" variant="outline" class="mods" value={mods} onValueChange={setMods}>
        <ToggleGroup.Item value="weak" class="mod">×2 Weakness</ToggleGroup.Item>
        <ToggleGroup.Item value="resist" class="mod">−30 Resistance</ToggleGroup.Item>
      </ToggleGroup.Root>
    </div>
  </section>

  <section class="sec" role="group" aria-label="Target">
    <div class="label">Target</div>
    <Item.Root variant="muted" class="target">
      {#if chosen}<Item.Media><span class="thumb {opp}"><Card card={findCard(chosen.iid)} size="xs" draggable={false} lift={false} /></span></Item.Media>{/if}
      <Item.Content class="who">
        <Item.Title class="tname">{chosen?.name ?? 'No Pokémon'}</Item.Title>
        <Item.Description class="where">{place}</Item.Description>
      </Item.Content>
      <Item.Actions>
        <Button variant="outline" size="sm" class="change" onclick={change} disabled={candidates.length < 2}>Change ›</Button>
      </Item.Actions>
    </Item.Root>
    {#if chosen && left !== null && damage >= left}
      <p class="ko" data-ko>{damage} is enough to Knock Out {chosen.name}.</p>
    {/if}
  </section>

  <Button class="go" onclick={confirm} disabled={!name.trim() || !chosen}>
    Attack {chosen?.name ?? ''} for {damage}
  </Button>
</div>

<style>
  /* Layout, the touch sizes and the board's own Energy dots: the controls
     are ui components, so their sizes are set through :global (plain CSS
     outranks their layered Tailwind classes). */
  .attack { display: flex; flex-direction: column; gap: var(--space-1); padding: var(--space-2) var(--space-4) var(--space-4); font-family: var(--font-sans); }
  .ahead { display: flex; flex-direction: column; gap: var(--space-2); padding: var(--space-2) 0; }
  .aname { display: flex; align-items: center; gap: 10px; }
  h2 { margin: 0; flex: 1; min-width: 0; font: 600 var(--fs-22)/1.2 var(--font-sans); }
  .attack :global(.printed) { height: auto; font: 600 var(--fs-22) var(--font-mono); }
  .effect { margin: 0; font-size: var(--fs-14); line-height: 1.5; color: var(--ui-muted-foreground); }
  .cost { display: flex; gap: 3px; }
  .dot { display: block; width: 14px; height: 14px; border-radius: 50%; background: var(--energy-colorless); }
  .dot[data-e='grass'] { background: var(--energy-grass); }
  .dot[data-e='fire'] { background: var(--energy-fire); }
  .dot[data-e='water'] { background: var(--energy-water); }
  .dot[data-e='lightning'] { background: var(--energy-lightning); }
  .dot[data-e='psychic'] { background: var(--energy-psychic); }
  .dot[data-e='fighting'] { background: var(--energy-fighting); }
  .dot[data-e='darkness'] { background: var(--energy-darkness); }
  .dot[data-e='metal'] { background: var(--energy-metal); }
  .name { display: flex; flex-direction: column; gap: var(--space-1); padding: var(--space-2) 0; font-weight: 600; }
  .name :global(input) { height: auto; min-height: var(--touch-target); font-size: var(--fs-16); }
  .sec { display: flex; flex-direction: column; gap: var(--space-2); padding: var(--space-3) 0 var(--space-1); }
  .label { font-size: var(--fs-12); font-weight: 500; color: var(--ui-muted-foreground); }
  /* Damage: the stepper, then Weakness and Resistance beside it, or on
     their own row on a phone. */
  .dmg { display: flex; align-items: center; flex-wrap: wrap; gap: var(--space-2) var(--space-3); min-width: 0; }
  .dmg :global(.stepper) { padding: 0; flex-wrap: nowrap; }
  .dmg :global(.mods) { gap: 6px; width: auto; }
  .dmg :global(.mod) {
    height: auto;
    min-height: var(--touch-target);
    padding: 0 var(--space-4);
    border-radius: var(--radius-m);
    font: 600 var(--fs-14) var(--font-sans);
    white-space: nowrap;
  }
  .dmg :global(.mod[data-state='on']) { background: var(--ui-primary); border-color: var(--ui-primary); color: var(--ui-primary-foreground); }
  /* The target: its card ringed in its player's colour, name, place and
     HP left, and Change. */
  .attack :global(.target) { flex-wrap: nowrap; gap: 14px; padding: 10px 10px 10px var(--space-3); border-radius: var(--radius-l); border: 1px solid var(--ui-border); }
  .thumb { --cw: 105px; display: flex; border-radius: var(--radius-xs); }
  .thumb.p1 { box-shadow: 0 0 0 2px var(--seat-p1-mat); }
  .thumb.p2 { box-shadow: 0 0 0 2px var(--seat-p2-mat); }
  .attack :global(.who) { gap: 2px; min-width: 0; }
  .attack :global(.tname) { font-size: var(--fs-16); font-weight: 600; }
  .attack :global(.where) { font: 500 var(--fs-13) var(--font-mono); color: var(--ui-muted-foreground); }
  .attack :global(.change) { height: auto; min-height: var(--touch-target); padding: 0 var(--space-3) 0 var(--space-4); font: 600 var(--fs-14) var(--font-sans); }
  .ko { margin: 0; font-size: var(--fs-13); color: var(--ui-destructive); }
  .attack :global(.go) {
    margin-top: var(--space-4);
    height: auto;
    min-height: 56px;
    border-radius: var(--radius-l);
    font: 700 var(--fs-16) var(--font-sans);
  }
  /* On a touch screen the controls grow to the panel's sizes. */
  :global(.card-menu.tablet) .dmg :global(.stepper button),
  :global(.card-menu.tablet) .dmg :global(.mod) { min-height: 52px; }
  :global(.card-menu.tablet) .dmg :global(.stepper button) { min-width: 56px; font-size: var(--fs-16); }
  :global(.card-menu.tablet) .dmg :global(.stepper input) { width: 110px; min-height: 52px; font-size: var(--fs-22); }
  :global(.card-menu.tablet) .effect { font-size: var(--fs-15); }
  :global(.card-menu.tablet) .attack { padding: var(--space-5) var(--space-6) var(--space-6); }
  :global(.card-menu.tablet) h2 { font-size: var(--fs-24); }
  :global(.card-menu.phone) .dmg { flex-direction: column; align-items: stretch; }
  :global(.card-menu.phone) .dmg :global(.stepper button) { min-height: 52px; min-width: 56px; }
  :global(.card-menu.phone) .dmg :global(.stepper input) { min-height: 52px; font-size: var(--fs-22); }
  :global(.card-menu.phone) .dmg :global(.mod) { flex: 1; }
  :global(.card-menu.phone) .attack :global(.where) { font-size: var(--fs-12); }
  /* In the popover everything is compact: 28px controls, 13px text. */
  :global(.card-menu.popover) .attack { padding: var(--space-1) 14px var(--space-3); }
  :global(.card-menu.popover) h2,
  :global(.card-menu.popover) .attack :global(.printed) { font-size: var(--fs-14); }
  :global(.card-menu.popover) .effect,
  :global(.card-menu.popover) .attack :global(.where),
  :global(.card-menu.popover) .ko { font-size: var(--fs-12); }
  :global(.card-menu.popover) .dot { width: 10px; height: 10px; }
  :global(.card-menu.popover) .dmg { gap: var(--space-1); }
  :global(.card-menu.popover) .dmg :global(.mod),
  :global(.card-menu.popover) .attack :global(.change) { min-height: 28px; height: 28px; padding: 0 var(--space-2); border-radius: var(--radius-s); font-size: var(--fs-12); }
  :global(.card-menu.popover) .attack :global(.target) { gap: 10px; padding: var(--space-2); border-radius: var(--radius-m); }
  :global(.card-menu.popover) .thumb { --cw: 72px; }
  :global(.card-menu.popover) .attack :global(.tname) { font-size: var(--fs-13); }
  :global(.card-menu.popover) .attack :global(.go) { margin-top: var(--space-2); min-height: 36px; height: 36px; border-radius: var(--radius-s); font-size: var(--fs-13); }
</style>
