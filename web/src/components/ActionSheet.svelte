<script>
  // A card's actions, from a menu model (lib/actions.js), in one of three
  // containers: a popover at the pointer (a mouse), a dialog with the card
  // beside its actions (a touch tablet), or a drawer from the bottom that
  // leaves the top of the board in view (a phone). The model is rebuilt as
  // the board changes, so the damage and conditions shown stay current
  // while the menu is open.
  import { app, cardInfo, imageSrc, nextImageStage } from '../lib/store.svelte.js';
  import { startTarget } from '../lib/target.js';
  import { energyType } from '../lib/actions.js';
  import { ICONS } from '../lib/icons.js';
  import * as Popover from '$lib/components/ui/popover/index.js';
  import * as Dialog from '$lib/components/ui/dialog/index.js';
  import * as Drawer from '$lib/components/ui/drawer/index.js';
  import * as Tabs from '$lib/components/ui/tabs/index.js';
  import * as ToggleGroup from '$lib/components/ui/toggle-group/index.js';
  import * as Item from '$lib/components/ui/item/index.js';
  import { Button } from '$lib/components/ui/button/index.js';
  import { Separator } from '$lib/components/ui/separator/index.js';
  import Card from './Card.svelte';
  import Stepper from './Stepper.svelte';

  const s = $derived(app.sheet);
  const model = $derived(s ? s.build() : null);
  const mode = $derived(!s ? '' : s.pointerType === 'mouse' ? 'popover' : app.layout === 'phone' ? 'phone' : 'tablet');
  const info = $derived(model?.card ? cardInfo(model.card.def) : null);
  // showText swaps the actions (phone) or the card's art (tablet) for its text.
  let showText = $state(false);
  // panel is an item's sub-panel ({component, props}) shown in place of
  // the sections: the attack panel, or Draw N and Look at top N.
  let panel = $state(null);
  // thumbStages is each row thumbnail's image stage (see imageSrc).
  let thumbStages = $state({});
  // pushed is set while the menu has a history entry for Back to close.
  let pushed = false;

  // The popover's anchor: the point the menu was opened at. The popover
  // opens to its right with its top there, and slides up or across to fit
  // the window, as a context menu does.
  const anchor = $derived(s ? { getBoundingClientRect: () => DOMRect.fromRect({ x: s.x, y: s.y, width: 0, height: 0 }) } : null);
  // While the attack panel's target is chosen on the board the menu is
  // hidden but stays mounted (the panel keeps its settings), and taps on
  // the board, Escape and focus belong to target mode, not the menu.
  const hidden = $derived(!!s?.hidden);
  // shown is set for a moment as the menu comes back from target mode:
  // the tap that chose the target ends target mode (lib/target.js, in the
  // capture phase) before the container sees it as a tap outside, which
  // must not close the menu.
  let shown = $state(false);
  const outside = $derived(hidden || shown ? 'ignore' : 'close');
  const escape = $derived(hidden ? 'ignore' : 'close');

  // drawerTop is where a phone's drawer starts: the bottom of the board's
  // part its layout marks (data-drawer-edge: the opponent's counters on a
  // phone held upright), read as the menu opens
  // (the board does not move under it), so the top of the board stays in
  // view.
  let drawerTop = $state(96);
  $effect(() => {
    s;
    showText = false;
    panel = null;
    const counters = mode === 'phone' && (document.querySelector('main [data-drawer-edge]') || document.querySelector('main .counters'));
    if (counters) drawerTop = Math.round(counters.getBoundingClientRect().bottom);
  });
  // The card left play (a knock out, say): nothing is left to act on.
  $effect(() => {
    if (s && !model) close();
  });
  $effect(() => {
    if (s && mode !== 'popover' && !pushed) {
      history.pushState({ sheet: true }, '');
      pushed = true;
    }
  });

  // close clears the menu once, however it closes (✕, Escape, a tap
  // outside, a swipe, an action): a second call finds nothing to do, so the
  // history entry is popped once.
  function close() {
    app.sheet = null;
    if (pushed) {
      pushed = false;
      history.back();
    }
  }
  function popstate() {
    if (!pushed) return;
    pushed = false;
    app.sheet = null;
  }
  let wasHidden = false;
  $effect(() => {
    if (wasHidden && !hidden) {
      shown = true;
      setTimeout(() => (shown = false), 300);
    }
    wasHidden = hidden;
  });
  // openChange is every container's onOpenChange: only a close matters,
  // and none while the menu is hidden for target mode. (Taps outside just
  // after it comes back never reach here: the containers ignore them.) A
  // container that closes itself must always clear the menu, or it would
  // stay closed while app.sheet stays set.
  function openChange(open) {
    if (!open && !hidden) close();
  }
  // choose runs an item, or for one that needs a destination closes the
  // menu and leaves the choice to a tap on the board.
  function choose(item) {
    if (item.panel) {
      panel = item.panel;
      return;
    }
    // Another card's menu (an attachment's, from its Pokémon's) takes the
    // menu's place, keeping its history entry for Back to close.
    if (item.menu) {
      app.sheet = { ...s, build: item.menu };
      return;
    }
    close();
    if (item.target) startTarget(item.target);
    else item.run();
  }

  // A swipe down on the phone drawer's header closes it (the drawer's own
  // drag does too).
  let y0 = null;
  function swipeEnd(ev) {
    if (y0 !== null && ev.clientY - y0 > 60) close();
    y0 = null;
  }
</script>

<svelte:window onpopstate={popstate} />

{#snippet icon(name)}
  {@const Lucide = ICONS[name]}
  <Lucide aria-hidden="true" data-icon={name} />
{/snippet}

{#snippet text()}
  <pre class="text">{model.text ?? info?.text ?? (model.card.def ? 'Loading card text…' : 'No card text.')}</pre>
{/snippet}

<!-- A row's picture of its card (the Attached list): the card's small
     image, or its Energy colour or initial while it has none. Not a .card:
     it is part of its row's button, which is the target. -->
{#snippet thumb(c)}
  {@const ti = cardInfo(c.def)}
  <span class="thumb" aria-hidden="true">
    {#if imageSrc(ti, 'low.webp', thumbStages[c.iid] ?? 0)}
      <img src={imageSrc(ti, 'low.webp', thumbStages[c.iid] ?? 0)} alt="" draggable="false" onerror={() => (thumbStages[c.iid] = nextImageStage(ti, thumbStages[c.iid] ?? 0))} />
    {:else if ti?.category === 'Energy' || /energy/i.test(c.name || '')}
      <span class="tok" data-e={energyType(c)}>{energyType(c).slice(0, 1).toUpperCase()}</span>
    {:else}
      <span class="tok tile">{(c.name || '?').slice(0, 1)}</span>
    {/if}
  </span>
{/snippet}

{#snippet back()}
  <Button variant="outline" class="back" onclick={() => (panel = null)}>‹ Actions</Button>
{/snippet}

<!-- One item: in the popover a menu row, on touch an outlined button (the
     primary one filled, a destructive one in the danger colour). The label
     stays the first child: the cost, icon, damage and chevron are placed
     around it by order. -->
{#snippet row(item)}
  {@const opens = !!(item.panel || item.menu || item.opens)}
  <Button
    variant={item.primary ? 'default' : item.danger ? 'destructive' : 'outline'}
    class={['item', { primary: item.primary, danger: item.danger, opens }]}
    data-slot={mode === 'popover' ? 'menu-row' : 'button'}
    onclick={() => choose(item)}
  >
    <span class="lbl">{item.label}</span>
    {#if item.detail}<span class="detail" data-detail>{item.detail}</span>{/if}
    {#if item.cost?.length}<span class="cost" aria-hidden="true">{#each item.cost as c, i (i)}<i class="dot" data-e={c.toLowerCase()}></i>{/each}</span>{/if}
    {#if item.icon}<span class="ico" aria-hidden="true">{@render icon(item.icon)}</span>{/if}
    {#if item.target}<span class="tgt" aria-hidden="true">{@render icon('target')}</span>{/if}
    {#if (item.panel && mode === 'popover') || item.menu || item.opens}<span class="chev" aria-hidden="true">{@render icon('chevron')}</span>{/if}
  </Button>
{/snippet}

<!-- The sections, the same in every container: sentence-case labelled
     groups of rows or buttons, the damage a button group around a number
     field, the conditions a toggle group, the attached cards item rows. -->
{#snippet body()}
  <div class="body">
    {#if showText && mode === 'phone'}
      {@render text()}
    {:else if panel}
      <!-- A panel can close the menu as it acts, which clears panel
           while it is still on screen. -->
      {@const Panel = panel?.component}
      {#if mode === 'popover'}{@render back()}{/if}
      <Panel {...panel?.props} {close} />
    {:else}
      <div class="sections">
      {#each model.sections as sec (sec.label)}
        <section class="sec" class:other={sec.label === 'Other'} role="group" aria-label={sec.label}>
          <div class="label">{sec.label}</div>
          {#if sec.stepper}
            <Stepper {...sec.stepper} label="{sec.label} total" />
          {:else if sec.toggles}
            <ToggleGroup.Root
              type="multiple"
              class="row toggles"
              value={sec.toggles.filter((t) => t.on).map((t) => t.label)}
              onValueChange={(on) => sec.toggles.forEach((t) => on.includes(t.label) !== t.on && t.set(!t.on))}
            >
              {#each sec.toggles as t (t.label)}
                <ToggleGroup.Item value={t.label} variant="outline" class="cond">{t.label}</ToggleGroup.Item>
              {/each}
            </ToggleGroup.Root>
          {:else if sec.list}
            <Item.Group class="row list">
              {#each sec.items as item (item.key ?? item.label)}
                <Item.Root size="sm" class="item listed">
                  {#snippet child({ props })}
                    <!-- The picture comes after the name in the markup (the
                         row's name starts with the card's) and before it
                         on screen, by order. -->
                    <button {...props} onclick={() => choose(item)}>
                      <Item.Content class="min-w-0">
                        <Item.Title class="lbl">{item.label}</Item.Title>
                        {#if item.detail}<Item.Description class="detail" data-detail>{item.detail}</Item.Description>{/if}
                      </Item.Content>
                      {#if item.thumb}<Item.Media class="order-first">{@render thumb(item.thumb)}</Item.Media>{/if}
                      <span class="chev" aria-hidden="true">{@render icon('chevron')}</span>
                    </button>
                  {/snippet}
                </Item.Root>
              {/each}
            </Item.Group>
          {:else}
            <div class="row" class:grid={sec.grid}>
              {#each sec.items as item (item.key ?? item.label)}{@render row(item)}{/each}
            </div>
          {/if}
        </section>
      {/each}
      </div>
    {/if}
  </div>
{/snippet}

<!-- The touch header: the title, a mono line of facts, the damage tag;
     on a phone the card, its Energy and the Card text link too. -->
{#snippet head()}
  <header class:sub={!!panel} onpointerdown={(ev) => (y0 = ev.clientY)} onpointerup={swipeEnd} onpointercancel={() => (y0 = null)}>
    {#if panel}
      <!-- A panel's header: back to the actions, then the card it belongs
           to (on a phone, where the card is not beside it). -->
      {@render back()}
      <span class="ctx">{mode === 'phone' ? model.title : ''}</span>
    {:else}
      {#if mode === 'phone' && model.card}
        <div class="art"><Card card={model.card} draggable={false} lift={false} onclick={() => (showText = !showText)} /></div>
      {/if}
      <div class="meta">
        {#if mode === 'tablet'}<Dialog.Title class="title">{model.title}</Dialog.Title>{:else}<Drawer.Title class="title">{model.title}</Drawer.Title>{/if}
        {#if model.chain}<div class="chain">{model.chain}</div>{/if}
        <div class="facts">
          <!-- Each fact stays on one line; the line wraps between them. -->
          {#if model.summary}<span class="sum">{#each model.summary.split(' · ') as part, i (i)}{i ? ' · ' : ''}<span class="part">{part}</span>{/each}</span>{/if}
          {#if model.damage || (mode === 'phone' && model.energy?.length)}
            <span class="tags">
              {#if model.damage}<span class="tag" aria-label="{model.damage} damage">−{model.damage}</span>{/if}
              {#if mode === 'phone'}{#each model.energy || [] as e, i (i)}<i class="dot" class:special={e.special} data-e={e.type}></i>{/each}{/if}
            </span>
          {/if}
        </div>
        {#if mode === 'phone' && model.card}
          <Button variant="link" class="linkish" aria-expanded={showText} onclick={() => (showText = !showText)}>{showText ? 'Actions ›' : 'Card text ›'}</Button>
        {/if}
      </div>
    {/if}
    <Button variant="ghost" size="icon" class="close" aria-label="Close" onclick={close}>{@render icon('close')}</Button>
  </header>
{/snippet}

{#if model && mode === 'popover'}
  <Popover.Root open onOpenChange={openChange}>
    <Popover.Content
      customAnchor={anchor}
      side="right"
      align="start"
      sideOffset={0}
      collisionPadding={8}
      trapFocus={false}
      interactOutsideBehavior={outside}
      escapeKeydownBehavior={escape}
      onFocusOutside={(ev) => (hidden || shown) && ev.preventDefault()}
      onOpenAutoFocus={(ev) => ev.preventDefault()}
      oncontextmenu={(ev) => ev.preventDefault()}
      role="dialog"
      aria-label={model.title}
      data-mode="popover"
      class="card-menu popover {hidden ? 'hidden' : ''}"
    >
      <div class="phead">
        <div class="ptitle">{model.title}</div>
        {#if model.chain}<div class="chain">{model.chain}</div>{/if}
        {#if model.summary}<div class="psum">{model.summary}</div>{/if}
      </div>
      <Separator />
      {@render body()}
    </Popover.Content>
  </Popover.Root>
{:else if model && mode === 'tablet'}
  <Dialog.Root open onOpenChange={openChange}>
    <Dialog.Content
      showCloseButton={false}
      trapFocus={!hidden}
      preventScroll={!hidden}
      preventBodyPointerEvents={!hidden}
      interactOutsideBehavior={outside}
      escapeKeydownBehavior={escape}
      aria-label={model.title}
      data-mode="tablet"
      class="card-menu tablet {hidden ? 'hidden' : ''}"
    >
      {#if model.card}
        <div class="side" data-part="card">
          {#if showText}
            {@render text()}
          {:else}
            <div class="art"><Card card={model.card} draggable={false} lift={false} onclick={() => (showText = true)} /></div>
          {/if}
          <Tabs.Root value={showText ? 'text' : 'card'} onValueChange={(v) => (showText = v === 'text')}>
            <Tabs.List aria-label="Show the card or its text" class="seg">
              <Tabs.Trigger value="card">Card</Tabs.Trigger>
              <Tabs.Trigger value="text">Text</Tabs.Trigger>
            </Tabs.List>
          </Tabs.Root>
        </div>
      {/if}
      <div class="main" data-part="sections">
        {@render head()}
        {@render body()}
      </div>
    </Dialog.Content>
  </Dialog.Root>
{:else if model && mode === 'phone'}
  <Drawer.Root open onOpenChange={openChange} direction="bottom" dismissible={!hidden}>
    <Drawer.Content
      trapFocus={!hidden}
      preventScroll={!hidden}
      preventBodyPointerEvents={!hidden}
      interactOutsideBehavior={outside}
      escapeKeydownBehavior={escape}
      aria-label={model.title}
      data-mode="phone"
      style="top: {drawerTop}px"
      class="card-menu phone {hidden ? 'hidden' : ''}"
    >
      <div class="main">
        {@render head()}
        {@render body()}
      </div>
    </Drawer.Content>
  </Drawer.Root>
{/if}

<style>
  /* Everything below is inside a ui container, which renders the elements
     itself, so the rules are global under .card-menu. Colours come from
     the ui components and the generated roles; what is left is layout,
     the touch sizes and the board's own Energy dots and thumbnails. Plain
     CSS outranks the components' Tailwind classes, which sit in a layer. */
  :global {
    .card-menu { font-family: var(--font-sans); }
    /* Hidden while the attack panel's target is chosen on the board. */
    .card-menu.hidden,
    [data-slot$='-overlay']:has(+ .card-menu.hidden) { display: none !important; }
    .card-menu .main { display: flex; flex-direction: column; flex: 1; min-width: 0; min-height: 0; }
    .card-menu .body { flex: 1; min-height: 0; overflow-y: auto; }

    /* Groups: a sentence-case label over a row of buttons. */
    .card-menu .sections .label { font-size: var(--fs-12); font-weight: 500; color: var(--ui-muted-foreground); padding: 0 var(--space-4) 6px; }
    .card-menu .sections .sec { padding: 10px 0 4px; }
    .card-menu .sections .row { display: flex; gap: var(--space-2); padding: 0 var(--space-4); }

    /* The touch buttons: 44px, outlined; the primary one filled. */
    .card-menu .sections .item,
    .card-menu .sections .cond {
      min-height: var(--touch-target);
      height: auto;
      padding: 0 var(--space-4);
      border-radius: var(--radius-m);
      border: 1px solid var(--ui-border);
      background: var(--ui-background);
      color: var(--ui-foreground);
      font: 500 var(--fs-14) var(--font-sans);
      white-space: nowrap;
      flex: none;
      display: inline-flex;
      align-items: center;
      justify-content: flex-start;
      gap: var(--space-2);
      cursor: default;
      /* The ui Button's press nudge, transition and ring are not the menu's. */
      transition: none;
      translate: none;
      background-clip: border-box;
      box-shadow: none;
    }
    .card-menu .sections .item:hover,
    .card-menu .sections .cond:hover { background: var(--ui-accent); }
    .card-menu .sections :is(.item, .cond):focus-visible { outline: 2px solid var(--ui-ring); outline-offset: 1px; }
    .card-menu .sections .cond[data-state='on'] { background: var(--ui-primary); border-color: var(--ui-primary); color: var(--ui-primary-foreground); }
    .card-menu .sections .lbl { text-align: left; }
    .card-menu .sections .detail { font: 600 var(--fs-14) var(--font-mono); color: var(--ui-muted-foreground); margin-left: auto; }
    .card-menu .sections .cost { order: -1; display: flex; gap: 3px; }
    .card-menu .sections .ico { order: -1; display: flex; }
    .card-menu .sections .tgt,
    .card-menu .sections .chev { display: flex; color: var(--ui-muted-foreground); margin-left: auto; }
    .card-menu .sections .detail ~ .chev { margin-left: 0; }
    .card-menu .sections :is(.ico, .tgt, .chev) svg { width: 1em; height: 1em; }
    .card-menu :is(.sections, header) .dot { display: block; width: 12px; height: 12px; border-radius: 50%; background: var(--energy-colorless); }
    .card-menu :is(.sections, header) .dot[data-e='grass'] { background: var(--energy-grass); }
    .card-menu :is(.sections, header) .dot[data-e='fire'] { background: var(--energy-fire); }
    .card-menu :is(.sections, header) .dot[data-e='water'] { background: var(--energy-water); }
    .card-menu :is(.sections, header) .dot[data-e='lightning'] { background: var(--energy-lightning); }
    .card-menu :is(.sections, header) .dot[data-e='psychic'] { background: var(--energy-psychic); }
    .card-menu :is(.sections, header) .dot[data-e='fighting'] { background: var(--energy-fighting); }
    .card-menu :is(.sections, header) .dot[data-e='darkness'] { background: var(--energy-darkness); }
    .card-menu :is(.sections, header) .dot[data-e='metal'] { background: var(--energy-metal); }
    /* Energy of every type (Rainbow Energy) in every type's colour; a
       Special Energy's dots ringed, as on the board. */
    .card-menu :is(.sections, header) .dot[data-e='any'] { background: conic-gradient(var(--energy-grass), var(--energy-fire), var(--energy-lightning), var(--energy-fighting), var(--energy-psychic), var(--energy-water), var(--energy-darkness), var(--energy-metal), var(--energy-grass)); }
    .card-menu :is(.sections, header) .dot.special { outline: 1.5px solid var(--ui-foreground); outline-offset: 1px; margin: 0 1.5px; }

    /* The Attached list: one full-width item row per card, its picture,
       name, kind and a chevron. */
    .card-menu .sections .row.list { flex-direction: column; gap: var(--space-1); }
    .card-menu .sections .item.listed { justify-content: flex-start; min-height: 52px; width: 100%; box-sizing: border-box; padding: var(--space-1) var(--space-3); gap: var(--space-3); white-space: normal; text-align: left; flex-wrap: nowrap; }
    .card-menu .sections .item.listed .lbl { font: 500 var(--fs-14) var(--font-sans); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
    .card-menu .sections .item.listed .detail { font: 500 var(--fs-13) var(--font-sans); margin-left: 0; white-space: nowrap; }
    .card-menu .sections .item.listed .chev { margin-left: auto; }
    .card-menu .sections .thumb { flex: none; display: block; height: 40px; aspect-ratio: 63 / 88; border-radius: 3px; overflow: hidden; background: var(--ui-muted); }
    .card-menu .sections .thumb img { width: 100%; height: 100%; object-fit: cover; display: block; }
    .card-menu .sections .tok { width: 100%; height: 100%; display: grid; place-items: center; font: 800 var(--fs-13) var(--font-sans); color: var(--glyph-ink); background: var(--energy-colorless); }
    .card-menu .sections .tok.tile { background: var(--card-face-trainer); color: var(--card-face-ink); }
    .card-menu .sections .tok[data-e='grass'] { background: var(--energy-grass); }
    .card-menu .sections .tok[data-e='fire'] { background: var(--energy-fire); }
    .card-menu .sections .tok[data-e='water'] { background: var(--energy-water); }
    .card-menu .sections .tok[data-e='lightning'] { background: var(--energy-lightning); }
    .card-menu .sections .tok[data-e='psychic'] { background: var(--energy-psychic); }
    .card-menu .sections .tok[data-e='fighting'] { background: var(--energy-fighting); }
    .card-menu .sections .tok[data-e='darkness'] { background: var(--energy-darkness); }
    .card-menu .sections .tok[data-e='metal'] { background: var(--energy-metal); }
    .card-menu .sections .item.primary { background: var(--ui-primary); border-color: var(--ui-primary); color: var(--ui-primary-foreground); font-weight: 600; }
    .card-menu .sections .item.primary:hover { background: var(--ui-primary); }
    .card-menu .sections .item.primary :is(.detail, .tgt) { color: inherit; }
    .card-menu .sections .item.primary .dot { box-shadow: 0 0 0 1.5px var(--ui-primary-foreground); }
    .card-menu .sections .item.danger { color: var(--ui-destructive); border-color: var(--ui-destructive); font-weight: 600; }
    /* An attack: taller, its cost, name and damage. */
    .card-menu .sections .sec[aria-label='Attack'] .item { min-height: 52px; min-width: 200px; font-size: var(--fs-15); font-weight: 600; }
    .card-menu .text { white-space: pre-wrap; font: var(--fs-14)/1.5 var(--font-sans); margin: 0; padding: var(--space-3) var(--space-4); }

    /* The touch header: the title, a mono line of facts, the damage tag. */
    .card-menu header { position: relative; display: flex; align-items: flex-start; gap: 14px; border-bottom: 1px solid var(--ui-border); }
    .card-menu .meta { display: flex; flex-direction: column; gap: 6px; min-width: 0; flex: 1; }
    .card-menu .title { margin: 0; font-weight: 600; line-height: 1.2; }
    .card-menu .chain { font: 500 var(--fs-13) var(--font-sans); color: var(--ui-muted-foreground); overflow-wrap: anywhere; }
    .card-menu .facts { display: flex; align-items: center; flex-wrap: wrap; gap: 10px; font: 500 var(--fs-13) var(--font-mono); color: var(--ui-muted-foreground); }
    .card-menu .part { white-space: nowrap; }
    .card-menu .tags { display: flex; align-items: center; gap: 6px; }
    .card-menu .tag { padding: 0 6px; border-radius: var(--radius-xs); background: var(--damage-bg); color: var(--damage-ink); font-weight: 600; }
    .card-menu .tags .dot { width: 10px; height: 10px; }
    .card-menu .linkish { align-self: flex-start; min-height: var(--touch-target); height: auto; padding: 0 var(--space-1); font: 600 var(--fs-14) var(--font-sans); }
    .card-menu .close { flex: none; width: var(--touch-target); height: var(--touch-target); }
    .card-menu .close svg { width: 18px; height: 18px; }
    .card-menu .back { flex: none; min-height: var(--touch-target); height: auto; padding: 0 14px 0 10px; font: 600 var(--fs-14) var(--font-sans); }
    .card-menu header.sub { align-items: center; }
    .card-menu .ctx { flex: 1; min-width: 0; text-align: center; font: 600 var(--fs-14) var(--font-sans); color: var(--ui-muted-foreground); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
    .card-menu .art { flex: none; }

    /* Phone: a drawer from below the opponent's counters to the bottom of
       the screen. Nothing in it scrolls sideways: a row's buttons share
       its width, two to a line, a button whose label needs more taking the
       line and wrapping its label; three or more attacks one per line;
       Conditions three across, Other two across. */
    /* Clear of a sideways phone's notch: the safe-area insets (zero
       upright) inside the drawer's sides. */
    .card-menu.phone { max-height: none; margin-top: 0; padding-inline: env(safe-area-inset-left, 0px) env(safe-area-inset-right, 0px); }
    .card-menu.phone > .main { min-height: 0; }
    .card-menu.phone header { padding: 10px 12px 14px var(--space-4); touch-action: none; }
    .card-menu.phone header.sub { padding: 10px 12px 12px; gap: var(--space-2); }
    .card-menu.phone .art { --cw: 96px; }
    .card-menu.phone .title { font-size: var(--fs-19); margin-top: var(--space-1); }
    .card-menu.phone .facts { flex-direction: column; align-items: flex-start; gap: 6px; font-size: var(--fs-12); }
    .card-menu.phone .body { padding: var(--space-1) 0 30px; }
    .card-menu.phone .sections .row { flex-wrap: wrap; }
    .card-menu.phone .sections .row .item:not(.listed) { flex: 1 1 auto; min-width: calc(50% - var(--space-1)); max-width: 100%; box-sizing: border-box; justify-content: center; white-space: normal; text-align: center; padding-top: var(--space-1); padding-bottom: var(--space-1); }
    .card-menu.phone .sections .sec[aria-label='Attack'] .item { justify-content: flex-start; text-align: left; }
    .card-menu.phone .sections .sec[aria-label='Attack'] .row:has(> .item:nth-child(3)) .item { flex-basis: 100%; }
    .card-menu.phone .sections .row.condgles { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); width: auto; }
    .card-menu.phone .sections .row.condgles .cond { min-width: 0; justify-content: center; padding: 0 var(--space-2); }
    .card-menu.phone .sections .sec.other .row { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .card-menu.phone .sections .row.grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .card-menu.phone .sections .item.listed { min-height: 56px; }
    .card-menu.phone .stepper { flex-wrap: nowrap; gap: 6px; }
    .card-menu.phone .stepper .sp { display: none; }
    .card-menu.phone .stepper .steps { flex: 1; min-width: 0; }
    .card-menu.phone .stepper button { min-height: 48px; min-width: 52px; padding: 0 var(--space-2); }
    /* The field takes the row's spare width; width 0 keeps its own width
       from pushing the row past the screen. */
    .card-menu.phone .stepper input { flex: 1; min-width: 0; width: 0; min-height: 48px; font-size: var(--fs-19); }

    /* Tablet: a centred dialog, the card on the left; only the actions
       scroll. */
    .card-menu.tablet {
      display: flex;
      gap: 0;
      padding: 0;
      width: min(900px, 94vw);
      max-width: none;
      height: min(660px, 90vh);
      border-radius: var(--radius-xl);
      overflow: hidden;
    }
    .card-menu.tablet .side {
      width: 320px;
      flex: none;
      padding: var(--space-6);
      background: var(--ui-muted);
      border-right: 1px solid var(--ui-border);
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
      align-items: center;
      min-height: 0;
    }
    .card-menu.tablet .side .text { overflow-y: auto; flex: 1; padding: 0; align-self: stretch; }
    .card-menu.tablet .art { --cw: min(260px, calc((90vh - 140px) * 63 / 88)); }
    .card-menu.tablet header { padding: var(--space-5) var(--space-5) 14px var(--space-6); }
    .card-menu.tablet header.sub { padding: var(--space-4) var(--space-5) 14px var(--space-4); }
    .card-menu.tablet .title { font-size: var(--fs-22); }
    .card-menu.tablet .body { padding: 6px var(--space-2) var(--space-5); }
    .card-menu.tablet .sections .sec { padding: var(--space-3) 0 2px; }
    .card-menu.tablet .sections .row { flex-wrap: wrap; }
    .card-menu.tablet .seg { height: auto; }
    .card-menu.tablet .seg [data-slot='tabs-trigger'] { min-height: var(--touch-target); padding: 0 22px; font: 600 var(--fs-14) var(--font-sans); }
    .card-menu.tablet .seg [data-slot='tabs-trigger'][data-state='active'] { background: var(--ui-primary); color: var(--ui-primary-foreground); }

    /* Mouse popover: at the pointer, compact menu rows, today's sizes. */
    .card-menu.popover {
      width: var(--popover-width);
      max-height: 80vh;
      padding: 0;
      gap: 0;
      overflow: hidden;
      display: flex;
      flex-direction: column;
      font-size: var(--fs-13);
    }
    .card-menu.popover .phead { padding: var(--space-3) 14px 10px; }
    .card-menu.popover .ptitle { font: var(--fw-ui-title) var(--fs-ui-title)/var(--lh-ui-title) var(--font-sans); }
    .card-menu.popover .chain { margin-top: 2px; font-size: var(--fs-12); }
    .card-menu.popover .psum { margin-top: 2px; font: 500 var(--fs-12) var(--font-mono); color: var(--ui-muted-foreground); }
    .card-menu.popover .body { padding-bottom: var(--space-1); }
    .card-menu.popover .sections .sec { padding: 0; }
    .card-menu.popover .sections .label { padding: var(--space-2) 14px 2px; }
    .card-menu.popover .sections .row { flex-direction: column; gap: 0; padding: 0; }
    .card-menu.popover .sections .item {
      min-height: 34px;
      min-width: 0;
      padding: 0 14px;
      border: none;
      border-radius: 0;
      background: none;
      font: 500 var(--fs-13) var(--font-sans);
      justify-content: flex-start;
    }
    .card-menu.popover .sections .item:hover { background: var(--ui-accent); }
    .card-menu.popover .sections .sec[aria-label='Attack'] .item { min-height: 34px; min-width: 0; font-size: var(--fs-13); }
    .card-menu.popover .sections .sec[aria-label='Attack'] .item:not(.primary) { font-weight: 500; }
    .card-menu.popover .sections .detail { font: 600 var(--fs-12) var(--font-mono); }
    .card-menu.popover :is(.sections, header) .dot { width: 10px; height: 10px; }
    .card-menu.popover .sections .cost { gap: 2px; }
    .card-menu.popover .sections :is(.ico, .tgt, .chev) { font-size: var(--fs-14); }
    /* The common action: a full-width filled button. */
    .card-menu.popover .sections .item.primary:not(.opens) {
      min-height: 32px;
      margin: var(--space-1) 14px 6px;
      border-radius: var(--radius-s);
      justify-content: center;
      background: var(--ui-primary);
      color: var(--ui-primary-foreground);
      font-weight: 600;
    }
    /* The first attack: a highlighted row. */
    .card-menu.popover .sections .item.primary.opens { background: var(--ui-accent); color: var(--ui-foreground); font-weight: 600; }
    .card-menu.popover .sections .item.primary.opens .detail { color: var(--ui-muted-foreground); }
    .card-menu.popover .sections .item.primary .dot { box-shadow: none; }
    .card-menu.popover .sections .item.danger { color: var(--ui-destructive); background: none; font-weight: 600; }
    .card-menu.popover .sections .item.danger:hover { background: var(--ui-accent); }
    /* Plain moves: a grid of small outlined buttons. */
    .card-menu.popover .sections .row.grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--space-1); padding: var(--space-1) 14px var(--space-2); }
    .card-menu.popover .sections .row.grid .item {
      min-height: 28px;
      padding: 0 6px;
      justify-content: center;
      border: 1px solid var(--ui-input);
      border-radius: var(--radius-s);
      background: var(--ui-background);
      font-size: var(--fs-12);
    }
    .card-menu.popover .sections .row.grid .item:hover { background: var(--ui-accent); }
    /* Attached comes after Other, under a divider: 44px rows with a 32px
       picture. */
    .card-menu.popover .sections .sec[aria-label='Attached'] { margin-top: 6px; border-top: 1px solid var(--ui-border); }
    .card-menu.popover .sections .row.list { gap: 0; }
    .card-menu.popover .sections .item.listed { min-height: 44px; padding: 0 14px; gap: 10px; border-radius: 0; border: none; background: none; }
    .card-menu.popover .sections .item.listed:hover { background: var(--ui-accent); }
    .card-menu.popover .sections .item.listed .lbl { font-size: var(--fs-13); }
    .card-menu.popover .sections .item.listed .detail { font: 500 var(--fs-12) var(--font-sans); }
    .card-menu.popover .sections .thumb { height: 32px; }
    /* Other comes under a divider, without its label. */
    .card-menu.popover .sections .sec.other { margin-top: 6px; border-top: 1px solid var(--ui-border); }
    .card-menu.popover .sections .sec.other .label { display: none; }
    .card-menu.popover .sections .row.condgles { flex-direction: row; flex-wrap: wrap; gap: var(--space-1); padding: var(--space-1) 14px var(--space-2); width: auto; }
    .card-menu.popover .sections .cond { min-height: 26px; height: 26px; padding: 0 9px; font-size: var(--fs-12); border-radius: var(--radius-pill); }
    .card-menu.popover .back { min-height: 28px; height: 28px; margin: var(--space-2) 14px 0; padding: 0 10px 0 var(--space-2); border-radius: var(--radius-s); font-size: var(--fs-12); }
    .card-menu.popover .stepper { flex-wrap: nowrap; gap: var(--space-1); padding: var(--space-1) 14px 6px; }
    .card-menu.popover .stepper .sp { flex: 1; width: auto; }
    .card-menu.popover .stepper button { min-height: 28px; height: 28px; min-width: 30px; padding: 0 var(--space-2); border-radius: var(--radius-s); font-size: var(--fs-12); }
    .card-menu.popover .stepper input { width: 52px; min-height: 28px; height: 28px; border-radius: var(--radius-s); font-size: var(--fs-13); }
  }
</style>
