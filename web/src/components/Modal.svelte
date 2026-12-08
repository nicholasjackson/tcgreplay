<script>
  // Modals: a pile (discard, Lost Zone), a hand, a deck search, the top N cards,
  // the end-of-turn prompt when the clipboard is unavailable, and About
  // (the fan-project notice, card-data credit and help link, from the
  // notice file the website shares).
  import { app, cardInfo, imageSrc, nextImageStage, openSheet } from '../lib/store.svelte.js';
  import { categoryOf, handMenu, openDeckList, openSearch, pileCardActions, pileCells, seatArgs } from '../lib/actions.js';
  import { act } from '../lib/ws.js';
  import * as Dialog from '$lib/components/ui/dialog/index.js';
  import * as Item from '$lib/components/ui/item/index.js';
  import * as ButtonGroup from '$lib/components/ui/button-group/index.js';
  import * as Tooltip from '$lib/components/ui/tooltip/index.js';
  import * as Select from '$lib/components/ui/select/index.js';
  import { Badge } from '$lib/components/ui/badge/index.js';
  import { Button } from '$lib/components/ui/button/index.js';
  import { Input } from '$lib/components/ui/input/index.js';
  import Search from '@lucide/svelte/icons/search';
  import Shuffle from '@lucide/svelte/icons/shuffle';
  import RefreshCw from '@lucide/svelte/icons/refresh-cw';
  import HandCoins from '@lucide/svelte/icons/hand-coins';
  import { ICONS } from '../lib/icons.js';
  import Card from './Card.svelte';
  import { Textarea } from '$lib/components/ui/textarea/index.js';
  import notice from '../../../internal/notice/notice.json';

  const m = $derived(app.modal);
  // Every view is a dialog closed by the X in its corner (and Escape or a
  // click outside); on a touch screen the action cells carry their words,
  // and on a phone the view fills the screen.
  const touch = $derived(app.layout !== 'desktop');
  const phone = $derived(app.layout === 'phone');
  // The card-list views (pile, prizes, deck search, top N) follow the
  // PileActions design: a fixed header, then rows that scroll inside the
  // view.
  const listView = $derived(['pile', 'prizes', 'search', 'look'].includes(m?.kind));
  let filter = $state('');

  $effect(() => {
    if (m?.kind === 'search') filter = m.filter || '';
  });

  // A pile's cards top first: the board lists them bottom first, the top
  // card last. The view keeps the pile's order, never sorting it.
  const pileCards = $derived(m?.kind === 'pile' ? [...(app.board?.sides[m.seat]?.[m.zone] || [])].reverse() : []);
  // The prize view (the phone's Prizes counter): each slot, taken or not.
  const prizes = $derived(m?.kind === 'prizes' ? app.board?.sides[m.seat]?.prizes || [] : []);
  // The hand view: the cards the board knows of, then a back for each
  // card it does not.
  const handSide = $derived(m?.kind === 'hand' ? app.board?.sides[m.seat] : null);
  const handCards = $derived.by(() => {
    if (!handSide) return [];
    const known = handSide.hand || [];
    const backs = Array.from({ length: Math.max(0, handSide.hand_count - known.length) }, (_, i) => ({ iid: `${m.seat}-hidden-${i}`, hidden: true }));
    return [...known, ...backs];
  });
  const mayTake = $derived(m?.seat === app.human || app.snap?.mode === 'review');
  function takePrize(p) {
    const args = { slot: p.slot };
    if (m.seat !== app.human) args.seat = m.seat;
    act('take_prize', args);
  }

  // A deck search ends in a shuffle, as every searching card says: when
  // the view closes (Done, the X, Escape or anything else) after a card
  // left the deck and no one pressed Shuffle, the board shuffles. Plain
  // variables, not state, so the effect below does not track them.
  let search = { open: false, seat: null, took: false, shuffled: false };
  $effect(() => {
    const k = m?.kind;
    if (k === 'search' && !search.open) {
      search = { open: true, seat: m.seat, took: false, shuffled: false };
    } else if (k !== 'search' && search.open) {
      const { seat, took, shuffled } = search;
      search = { open: false, seat: null, took: false, shuffled: false };
      if (took && !shuffled) act('shuffle', { whose: seat });
    }
  });
  async function shuffleSearch() {
    await run(() => act('shuffle', { whose: m.seat }));
    search.shuffled = true;
  }

  async function run(fn) {
    if (m?.kind === 'search') search = { ...search, took: true, shuffled: false };
    await fn();
    // Searches and peeks are snapshots; refresh them after a change, unless
    // the view closed meanwhile (a refresh must not open it again).
    if (m?.kind === 'search') {
      const { seat } = m;
      const cards = await act('search_deck', { whose: seat, filter, ...seatArgs(seat) });
      if (cards !== undefined && app.modal?.kind === 'search') app.modal = { kind: 'search', seat, filter, cards: cards === true ? [] : cards };
    }
    if (m?.kind === 'look') {
      const was = m;
      const cards = await act('look_top', { n: was.n, whose: was.seat });
      if (cards && app.modal?.kind === 'look') app.modal = { ...was, cards };
    }
  }
  function close() {
    app.modal = null;
  }
  // cardMenu opens a listed card's actions, the same moves as its buttons.
  function cardMenu(c, from) {
    return (ev, type) =>
      openSheet(
        ev,
        () => ({
          title: c.name || c.iid,
          card: c,
          summary: `In ${m.seat}'s ${from === 'lost' ? 'Lost Zone' : from}`,
          sections: [{ label: 'Move', grid: true, items: pileCardActions(c, m.seat, from).map((a) => ({ label: a.label, run: () => run(a.run) })) }],
        }),
        type,
      );
  }
  // Deck list: rows grouped like a decklist, filtered by name.
  let listFilter = $state('');
  // Which copies the deck list shows. Hidden copies are in the deck or
  // prizes (for an opponent, possibly the hand).
  const shows = {
    all: { label: 'All cards', places: null },
    unplayed: { label: 'Unplayed (deck, prizes, hand)', places: ['deck', 'prizes', 'hidden', 'hand'] },
    undrawn: { label: 'Not drawn yet (deck, prizes)', places: ['deck', 'prizes', 'hidden'] },
  };
  // shown narrows a row to the copies the filter keeps.
  function shown(r) {
    const keep = shows[app.deckListShow]?.places;
    if (!keep) return r;
    const where = {};
    let count = 0;
    for (const p of keep) {
      if (r.where[p]) {
        where[p] = r.where[p];
        count += r.where[p];
      }
    }
    return { ...r, where, count };
  }
  const sections = $derived.by(() => {
    if (m?.kind !== 'decklist') return [];
    const f = listFilter.trim().toLowerCase();
    const groups = [
      { title: 'Pokémon', cat: 'Pokemon', rows: [] },
      { title: 'Trainer', cat: 'Trainer', rows: [] },
      { title: 'Energy', cat: 'Energy', rows: [] },
      { title: 'Other', cat: '', rows: [] },
    ];
    for (const row of m.rows) {
      const r = shown(row);
      if (!r.count) continue;
      if (f && !(r.name || 'unknown').toLowerCase().includes(f)) continue;
      (groups.find((g) => g.cat && g.cat === r.category) || groups[3]).rows.push(r);
    }
    return groups.filter((g) => g.rows.length);
  });
  const total = (rows) => rows.reduce((n, r) => n + r.count, 0);
  const places = ['active', 'bench', 'hand', 'discard', 'lost', 'stadium', 'deck', 'prizes', 'hidden'];
  function placeLabel(p) {
    if (p !== 'hidden') return p;
    return m.seat === app.human ? 'deck or prizes' : 'hidden';
  }
  // The card under the mouse, shown large beside the modal: enlarging it
  // in place would be clipped by the modal's scrolling.
  let preview = $state(null);
  // The large preview beside the view follows the mouse. A tap opens the
  // card's actions with the card (or, in the deck list, the card itself).
  function hover(ev, c) {
    if (ev.pointerType === 'mouse') preview = c;
  }
  const previewInfo = $derived(preview?.def ? cardInfo(preview.def) : null);
  // Which address the preview's art is loaded from (see imageSrc); reset
  // per card.
  let previewStage = $state(0);
  $effect(() => {
    preview;
    previewStage = 0;
  });
  $effect(() => {
    if (!m) preview = null;
  });
  // The dialog's name: its heading's words.
  const title = $derived.by(() => {
    if (m?.kind === 'pile') return `${m.seat} ${m.zone === 'lost' ? 'Lost Zone' : 'discard'}`;
    if (m?.kind === 'prizes') return `${m.seat} prizes`;
    if (m?.kind === 'search') return `Search ${m.seat} deck`;
    if (m?.kind === 'look') return `Top ${m.n} of ${m.seat} deck`;
    return null;
  });
  // groups splits a row's six cells as the design does: where a card can
  // go in play (hand, bench, attach), then the piles (deck, discard, lost).
  const groups = (cells) => [cells.slice(0, 3), cells.slice(3)];
</script>

<!-- Escape closes the view even when focus is outside it (a card menu
     opened from a row and closed again leaves it on the board). -->
<svelte:window onkeydown={(ev) => ev.key === 'Escape' && m && close()} />

<!-- A cell's icon, from lib/icons.js (Lucide). -->
{#snippet icon(name)}
  {@const I = ICONS[name]}<I data-icon={name} />
{/snippet}
<!-- One action cell. With a mouse an icon button named by its action,
     which shows as a tooltip (a disabled cell's tooltip says why); on a
     touch screen the icon and its word, which is its name, a fingertip's
     size. data-name is the action either way. -->
{#snippet cell(k)}
  {#if touch}
    <Button variant="outline" class="pab" data-name={k.name} title={k.run ? undefined : k.reason} disabled={!k.run} onclick={() => run(k.run)}>{@render icon(k.icon)}<span class="w">{k.word}</span></Button>
  {:else if k.run}
    <Tooltip.Root>
      <Tooltip.Trigger>
        {#snippet child({ props })}
          <Button {...props} variant="outline" size="icon" class="pab" aria-label={k.name} data-name={k.name} onclick={() => run(k.run)}>{@render icon(k.icon)}</Button>
        {/snippet}
      </Tooltip.Trigger>
      <Tooltip.Content>{k.name}</Tooltip.Content>
    </Tooltip.Root>
  {:else}
    <!-- A disabled button takes no pointer, so its wrapper shows the reason. -->
    <Tooltip.Root>
      <Tooltip.Trigger>
        {#snippet child({ props })}
          <span {...props} class="pabwrap"><Button variant="outline" size="icon" class="pab" aria-label={k.name} data-name={k.name} title={k.reason} disabled>{@render icon(k.icon)}</Button></span>
        {/snippet}
      </Tooltip.Trigger>
      <Tooltip.Content>{k.reason}</Tooltip.Content>
    </Tooltip.Root>
  {/if}
{/snippet}
<!-- A listed card: the card, its name over its category (pos, a position
     in the pile or the top N, before it), then all six action cells in two
     groups, an action the card can't take disabled with the reason. The
     card or its name opens its actions in words. -->
{#snippet row(c, from, pos)}
  <Item.Root role="listitem" class="prow" onpointerenter={(ev) => hover(ev, c)} onpointerleave={() => (preview = null)}>
    <Item.Media class="pcard">
      <Card card={c} size="xs" from="{m.seat}:{from}" lift={false} onmenu={cardMenu(c, from)} />
    </Item.Media>
    <Item.Content class="ptxt-wrap">
      <Button variant="link" class="ptxt" onclick={(ev) => cardMenu(c, from)(ev)}>
        <span class="nm">{c.name || c.iid}</span>
        <span class="cat">{#if pos}<span class="ppos">{pos}</span>{/if}{(pos ? ' · ' : '') + categoryOf(c)}</span>
      </Button>
    </Item.Content>
    <Item.Actions class="pa" role="group" aria-label={c.name || c.iid} data-cells>
      {#each groups(pileCells(c, m.seat, from)) as g, i (i)}
        <ButtonGroup.Root class="pgroup" role="presentation">
          {#each g as k (k.cell)}{@render cell(k)}{/each}
        </ButtonGroup.Root>
      {/each}
    </Item.Actions>
  </Item.Root>
{/snippet}
<!-- A header's Done (search and top N), beside the X. -->
{#snippet done()}
  <Button variant="outline" class="hb" onclick={close}>Done</Button>
{/snippet}

<Dialog.Root open={!!m} onOpenChange={(o) => !o && close()}>
  {#if m}
    <Dialog.Content
      class="view-dialog {phone ? 'phone' : ''} {touch ? 'touch' : ''} {listView ? 'lv' : ''}"
      data-kind={m.kind}
      aria-label={listView ? title : undefined}
      preventBodyPointerEvents={false}
      onOpenAutoFocus={(ev) => ev.preventDefault()}
    >
      {#if m.kind === 'pile'}
        <header class="vh"><Dialog.Title>{#snippet child({ props })}<h2 {...props} class="vt">{m.seat} {m.zone === 'lost' ? 'Lost Zone' : 'discard'} <Badge variant="secondary" class="n font-mono">{pileCards.length}</Badge></h2>{/snippet}</Dialog.Title></header>
        <div class="lvbody">
          <p class="note">{m.zone === 'lost' ? 'Top of the Lost Zone first (1 is the card on top). Cards keep the order they went in.' : 'Top of the discard first (1 is the card on top). Cards keep the order they were discarded in.'}</p>
          <div class="plist" role="list" aria-label={title}>
            {#each pileCards as c, i (c.iid)}
              {@render row(c, m.zone, i + 1)}
            {:else}
              <p class="empty">Empty.</p>
            {/each}
          </div>
        </div>
      {:else if m.kind === 'prizes'}
        <header class="vh"><Dialog.Title>{#snippet child({ props })}<h2 {...props} class="vt">{m.seat} prizes <Badge variant="secondary" class="n font-mono">{prizes.filter((p) => p.card).length}</Badge> left</h2>{/snippet}</Dialog.Title></header>
        <div class="lvbody">
          <div class="grid prizegrid">
            {#each prizes as p (p.slot)}
              <div class="entry">
                {#if p.card}
                  <Card card={p.card} size="sm" draggable={false} lift={false} onclick={() => mayTake && takePrize(p)} />
                  {#if mayTake}<Button variant="outline" size="icon" class="take" aria-label="Take this prize into your hand" title="Take this prize into your hand" onclick={() => takePrize(p)}><HandCoins /></Button>{/if}
                {:else}
                  <span class="empty">Taken</span>
                {/if}
              </div>
            {/each}
          </div>
        </div>
      {:else if m.kind === 'hand'}
        <!-- A player's hand (the opponent's Hand chip): face down unless
             revealed, a known card marked with its name. -->
        <header class="vh"><Dialog.Title>{#snippet child({ props })}<h2 {...props} class="vt">{m.seat} hand <Badge variant="secondary" class="n font-mono">{handSide?.hand_count ?? 0}</Badge></h2>{/snippet}</Dialog.Title></header>
        <div class="vbody">
          <div class="grid" role="list" aria-label="{m.seat} hand">
            {#each handCards as c (c.iid)}
              <div class="entry" role="listitem" onpointerenter={(ev) => !c.hidden && hover(ev, c)} onpointerleave={() => (preview = null)}>
                <Card card={c} size="sm" from="{m.seat}:hand" lift={false} onmenu={c.hidden ? null : (ev, type) => openSheet(ev, () => handMenu(c), type)} />
              </div>
            {:else}
              <p class="empty">Empty.</p>
            {/each}
          </div>
        </div>
      {:else if m.kind === 'search'}
        <header class="vh search">
          <div class="hr"><Dialog.Title>{#snippet child({ props })}<h2 {...props} class="vt">Search {m.seat} deck</h2>{/snippet}</Dialog.Title>{#if phone}{@render done()}{/if}</div>
          <div class="hr tools">
            <form class="field" role="search" onsubmit={(ev) => { ev.preventDefault(); openSearch(m.seat, filter); }}>
              <ButtonGroup.Root class="fgroup">
                <Input bind:value={filter} aria-label="Filter the deck" placeholder={phone ? 'e.g. basic fighting' : 'e.g. basic fighting, supporter'} />
                <Button type="submit" variant="outline" size="icon" aria-label="Filter" title="Filter"><Search /></Button>
              </ButtonGroup.Root>
            </form>
            <Button variant="outline" class="hb" onclick={shuffleSearch}><Shuffle />Shuffle</Button>
            {#if !phone}{@render done()}{/if}
          </div>
        </header>
        <div class="lvbody">
          <p class="note">Sorted by category and name, never in deck order. The deck is shuffled when you close this if you took a card.</p>
          <div class="plist" role="list" aria-label={title}>
            {#each m.cards as c (c.iid)}
              {@render row(c, 'deck', 0)}
            {:else}
              <p class="empty">No matching cards.</p>
            {/each}
          </div>
        </div>
      {:else if m.kind === 'look'}
        <header class="vh"><div class="hr"><Dialog.Title>{#snippet child({ props })}<h2 {...props} class="vt">Top {m.n} of {m.seat} deck</h2>{/snippet}</Dialog.Title>{@render done()}</div></header>
        <div class="lvbody">
          <p class="note">Top card first.</p>
          <div class="plist" role="list" aria-label={title}>
            {#each m.cards as c, i (c.iid)}
              {@render row(c, 'deck', i + 1)}
            {/each}
          </div>
        </div>
      {:else if m.kind === 'decklist'}
        <header class="vh dlh">
          <Dialog.Title>{#snippet child({ props })}<h2 {...props} class="vt">{m.seat === app.human ? 'Your deck' : `${m.seat} deck`} <Badge variant="secondary" class="n font-mono">{total(sections.flatMap((s) => s.rows))}</Badge></h2>{/snippet}</Dialog.Title>
          <div class="hr tools">
            <Select.Root type="single" bind:value={app.deckListShow}>
              <Select.Trigger class="show" aria-label="Which cards to show">{shows[app.deckListShow]?.label}</Select.Trigger>
              <Select.Content>
                {#each Object.entries(shows) as [key, s] (key)}
                  <Select.Item value={key} label={s.label}>{s.label}</Select.Item>
                {/each}
              </Select.Content>
            </Select.Root>
            <Input class="find" bind:value={listFilter} aria-label="Find a card" placeholder="Find a card, e.g. meowth" />
            <Button variant="outline" class="hb" onclick={() => openDeckList(m.seat)}><RefreshCw />Refresh</Button>
          </div>
        </header>
        <div class="vbody">
          <p class="note">
            Every card and where each copy is now.
            {#if !app.reveal}Prizes are face down, so they count as {m.seat === app.human ? '"deck or prizes"' : '"hidden"'}; turn on Reveal all to place them.{/if}
          </p>
          {#each sections as s (s.title)}
            <h3 class="section">{s.title} · {total(s.rows)}</h3>
            <div class="grid">
              {#each s.rows as r (r.name)}
                <div class="entry dl" onpointerenter={(ev) => hover(ev, r)} onpointerleave={() => (preview = null)} role="presentation">
                  <Badge class="count font-mono">×{r.count}</Badge>
                  <Card card={{ iid: r.iid, name: r.name, def: r.def }} size="sm" draggable={false} lift={false} />
                  <div class="where">
                    {#each places.filter((p) => r.where[p]) as p}
                      <Badge variant="outline" class="place {p}">{r.where[p]} {placeLabel(p)}</Badge>
                    {/each}
                  </div>
                </div>
              {/each}
            </div>
          {:else}
            <p class="empty">No matching cards.</p>
          {/each}
        </div>
      {:else if m.kind === 'prompt'}
        <header class="vh"><Dialog.Title>{#snippet child({ props })}<h2 {...props} class="vt">Paste this to {app.assistant}</h2>{/snippet}</Dialog.Title></header>
        <Textarea class="prompt-text" readonly rows={3} value={m.text} onfocus={(ev) => ev.target.select()} />
      {:else if m.kind === 'about'}
        <header class="vh"><Dialog.Title>{#snippet child({ props })}<h2 {...props} class="vt">About tcgreplay</h2>{/snippet}</Dialog.Title></header>
        <div class="about">
          <p class="fan-notice">{notice.notice}</p>
          <p class="credit">
            {notice.credit.lead}{' '}
            {#each notice.credit.sources as s, i (s.url)}{#if i > 0}{i === notice.credit.sources.length - 1 ? ' and ' : ', '}{/if}<a href={s.url} target="_blank" rel="noopener">{s.name}</a>{/each}.
          </p>
          <p><a href={notice.help.url} target="_blank" rel="noopener">Get help</a> ({notice.help.label})</p>
        </div>
      {/if}
    </Dialog.Content>
  {/if}
</Dialog.Root>
{#if m && imageSrc(previewInfo, 'high.webp', previewStage)}
  <img class="preview" src={imageSrc(previewInfo, 'high.webp', previewStage)} alt={preview.name} onerror={() => (previewStage = nextImageStage(previewInfo, previewStage))} />
{/if}

<style>
  /* The preview beside the view on wide screens, over its right edge on
     narrow ones, above the dialog. */
  .preview {
    --mw: min(1000px, 94vw);
    position: fixed;
    z-index: 60;
    top: 6vh;
    left: min(calc(50% + var(--mw) / 2 + 16px), calc(100vw - var(--pw) - 16px));
    --pw: clamp(240px, calc(var(--cw) * 3), 600px);
    width: var(--pw);
    border-radius: calc(var(--pw) * 0.045);
    box-shadow: var(--shadow-dialog);
    pointer-events: none;
  }
  /* The dialog and the ui components inside it: global under the view's
     own class, since plain CSS here outranks the components' layered
     Tailwind classes. */
  :global {
    .view-dialog {
      --mw: min(1000px, 94vw);
      --pa: 36px;
      top: 6vh;
      translate: -50% 0;
      width: var(--mw);
      max-width: var(--mw);
      max-height: 86vh;
      display: block;
      border-radius: var(--radius-xl);
      overflow-y: auto;
      padding: var(--space-5) var(--space-6) var(--space-6);
      font-family: var(--font-sans);
      font-size: var(--fs-14);
    }
    .view-dialog.touch { --pa: var(--touch-target); }
    .view-dialog.phone {
      inset: 0;
      translate: none;
      width: 100vw;
      max-width: none;
      height: 100dvh;
      max-height: none;
      border-radius: 0;
      /* Clear of a sideways phone's notch (the insets are zero upright). */
      padding-left: calc(var(--space-6) + env(safe-area-inset-left, 0px));
      padding-right: calc(var(--space-6) + env(safe-area-inset-right, 0px));
    }
    .view-dialog.phone.touch > [data-slot='dialog-close'] { right: calc(var(--space-3) + env(safe-area-inset-right, 0px)); }
    /* A card dragged out of a view lands on the board: the view lets the
       pointer through and fades while the drag lasts. Important, as
       bits-ui sets the dialog's pointer events inline. */
    .dragging .view-dialog,
    .dragging [data-slot='dialog-overlay'] { pointer-events: none !important; opacity: 0.2; }
    .view-dialog .card { touch-action: pan-y; }
    /* The X: with a mouse as big as the Close button it replaces (58×32,
       the recorded size), a fingertip on touch. */
    .view-dialog > [data-slot='dialog-close'] { top: var(--space-4); right: var(--space-4); width: 58px; height: 32px; }
    .view-dialog.touch > [data-slot='dialog-close'] { top: var(--space-3); right: var(--space-3); width: var(--touch-target); height: var(--touch-target); }
    .view-dialog > [data-slot='dialog-close'] svg { width: 18px; height: 18px; }
    .view-dialog .vt { margin: 0; display: flex; align-items: center; gap: var(--space-2); font: 600 var(--fs-18)/1.3 var(--font-sans); }
    .view-dialog .vt .n { font-size: var(--fs-13); }
    .view-dialog .hb { flex: none; height: auto; min-height: 32px; padding: 0 12px; font: 500 var(--fs-13) var(--font-sans); }
    .view-dialog.touch .hb { min-height: var(--touch-target); }
    /* The search field: an input joined to its Filter button. */
    .view-dialog .field { display: flex; flex: 1; min-width: 0; }
    .view-dialog .fgroup { flex: 1; width: auto; min-width: 0; }
    .view-dialog .fgroup input { width: 0; flex: 1; min-width: 0; height: auto; min-height: 32px; }
    .view-dialog .fgroup button { height: auto; min-height: 32px; width: 32px; }
    .view-dialog.touch .fgroup input,
    .view-dialog.touch .fgroup button { min-height: var(--touch-target); }
    .view-dialog.touch .fgroup button { width: var(--touch-target); }
    .view-dialog .dlh .show { height: auto; min-height: 32px; }
    .view-dialog .dlh .find { width: 16rem; height: auto; min-height: 32px; }
    .view-dialog.touch .dlh .show,
    .view-dialog.touch .dlh .find { min-height: var(--touch-target); }
    /* A row: the card, its name over its category, then the two groups of
       cells. */
    .view-dialog .prow {
      display: grid;
      grid-template-columns: auto minmax(0, 1fr) auto;
      align-items: center;
      gap: var(--space-3);
      padding: 6px var(--space-2);
      border: 0;
      border-bottom: 1px solid var(--ui-border);
      border-radius: 0;
    }
    .view-dialog .prow:last-child { border-bottom: 0; }
    .view-dialog .prow .card { --w: 40px; }
    .view-dialog.touch .prow .card { --w: var(--touch-target); }
    .view-dialog .ptxt-wrap { min-width: 0; }
    .view-dialog .ptxt {
      width: 100%;
      height: auto;
      min-height: 0;
      display: flex;
      flex-direction: column;
      align-items: flex-start;
      gap: 2px;
      padding: 0;
      color: inherit;
      text-align: left;
      text-decoration: none;
    }
    .view-dialog.touch .ptxt { min-height: var(--touch-target); justify-content: center; }
    .view-dialog .ptxt .nm { max-width: 100%; font: 600 var(--fs-14)/1.4 var(--font-sans); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
    .view-dialog .ptxt .cat { max-width: 100%; font: 500 var(--fs-12)/1.35 var(--font-sans); color: var(--ui-muted-foreground); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
    .view-dialog .ptxt .ppos { font: 500 var(--fs-11)/1.3 var(--font-mono); }
    .view-dialog .pa { display: flex; flex-wrap: nowrap; gap: var(--space-4); }
    .view-dialog .pgroup { flex: none; }
    .view-dialog .pab { width: var(--pa); height: var(--pa); min-width: 0; min-height: 0; padding: 0; }
    .view-dialog .pab svg { width: 18px; height: 18px; }
    .view-dialog .pabwrap { display: inline-flex; }
    .view-dialog .pgroup > .pabwrap:not(:first-child) .pab { border-top-left-radius: 0; border-bottom-left-radius: 0; border-left-width: 0; }
    .view-dialog .pgroup > .pabwrap:not(:last-child) .pab { border-top-right-radius: 0; border-bottom-right-radius: 0; }
    /* Disabled: still in its place and recognisable, but flat and faded. */
    .view-dialog .pab:disabled { opacity: 1; background: var(--ui-muted); color: var(--ui-muted-foreground); }
    .view-dialog .pab:disabled svg { opacity: 0.5; }
    /* On touch each cell carries its word. */
    .view-dialog.touch .pa { gap: var(--space-2); }
    .view-dialog.touch .pab { width: auto; height: auto; min-height: var(--touch-target); padding: 0 var(--space-3); gap: 6px; font: 500 var(--fs-13) var(--font-sans); }
    .view-dialog.touch .pab svg { width: 20px; height: 20px; }
    /* On a phone the groups wrap under the name: three columns, one row
       per group. */
    .view-dialog.phone .prow { grid-template-columns: auto minmax(0, 1fr); gap: var(--space-2) 10px; padding: var(--space-2); }
    .view-dialog.phone .pa { grid-column: 1 / -1; display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--space-1); }
    .view-dialog.phone .pgroup { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); width: 100%; }
    .view-dialog.phone .pgroup > * { min-width: 0; }
    .view-dialog.phone .pab { width: 100%; padding: 0 var(--space-1); }
    .view-dialog.phone .pabwrap .pab { width: 100%; }
    .view-dialog.phone .pabwrap { display: flex; }
    .view-dialog .take { position: absolute; right: 6px; bottom: 6px; }
    .view-dialog.touch .take { width: var(--touch-target); height: var(--touch-target); }
    .view-dialog .count { position: absolute; top: -6px; right: 14px; z-index: 2; }
    .view-dialog .place { font: 500 var(--fs-11) var(--font-sans); padding: 1px 6px; height: auto; }
    .view-dialog .place.active,
    .view-dialog .place.bench { background: var(--ui-primary); border-color: var(--ui-primary); color: var(--ui-primary-foreground); }
    .view-dialog .place.hand { background: var(--selected); color: var(--ink); }
    .view-dialog .place.prizes { background: var(--warn-bg); border-color: var(--warn-line); color: var(--warn-ink); }
    .view-dialog .place.discard,
    .view-dialog .place.lost { background: var(--danger-bg); border-color: var(--danger-line); color: var(--danger); }
  }
  /* The views' own layout. */
  .vh { display: flex; align-items: center; gap: var(--space-2); flex-wrap: wrap; padding: 0 70px var(--space-3) 0; border-bottom: 1px solid var(--ui-border); }
  :global(.view-dialog.touch) .vh { padding-right: 56px; }
  .hr { display: flex; align-items: center; gap: var(--space-2); min-width: 0; flex: 1; }
  .hr :global(.vt) { flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .dlh :global(.vt) { margin-right: auto; }
  .dlh .tools { flex: 0 1 auto; flex-wrap: wrap; justify-content: flex-end; }
  /* The card-list views: the header stays put and the rows scroll. */
  :global(.view-dialog.lv) { display: flex; flex-direction: column; overflow: hidden; padding-bottom: 0; gap: 0; }
  :global(.view-dialog.lv) .vh { flex-direction: column; align-items: stretch; flex-wrap: nowrap; flex: none; }
  :global(.view-dialog.lv:not(.phone)) .vh.search { flex-direction: row; align-items: center; }
  :global(.view-dialog.lv:not(.phone)) .vh.search .hr:first-child { flex: 0 1 auto; min-width: 8em; }
  :global(.view-dialog.lv:not(.phone)) .vh.search .tools { flex: 1 1 auto; justify-content: flex-end; }
  :global(.view-dialog.lv:not(.phone)) .vh.search .field { flex: 0 1 360px; }
  :global(.view-dialog.lv.phone) { padding: 0 env(safe-area-inset-right, 0px) 0 env(safe-area-inset-left, 0px); }
  :global(.view-dialog.lv.phone) .vh { padding: var(--space-3) 56px var(--space-3) var(--space-4); gap: var(--space-2); }
  .lvbody { flex: 1 1 auto; min-height: 0; display: flex; flex-direction: column; gap: var(--space-2); padding-top: var(--space-3); }
  :global(.view-dialog.phone) .lvbody { padding: var(--space-3) var(--space-4) 0; }
  .vbody { padding-top: var(--space-2); }
  :global(.view-dialog.lv) .note { margin: 0; line-height: 1.35; }
  .plist { flex: 1 1 auto; min-height: 0; overflow-y: auto; overscroll-behavior: contain; margin: 0 calc(-1 * var(--space-2)); padding-bottom: var(--space-4); }
  .prizegrid { overflow-y: auto; min-height: 0; margin-top: var(--space-1); padding: 6px 0 var(--space-6); }
  /* The Textarea is a ui component, so its rule is global. */
  :global(.prompt-text) { field-sizing: fixed; min-height: 0; width: 100%; margin-top: 10px; box-sizing: border-box; padding: 6px var(--space-2); border: 1px solid var(--ui-input); border-radius: var(--radius-s); background: transparent; color: inherit; font: var(--fs-13) var(--font-mono); }
  .about { max-width: 40rem; overflow-wrap: anywhere; }
  .about p { margin: 10px 0 0; line-height: 1.45; }
  .about a { color: var(--ui-primary); }
  .note { color: var(--ui-muted-foreground); font-size: var(--fs-12); margin: var(--space-2) 0 6px; }
  .grid { display: flex; flex-wrap: wrap; gap: var(--space-3); margin-top: var(--space-3); }
  .entry { display: flex; flex-direction: column; align-items: center; gap: var(--space-1); position: relative; }
  .empty { color: var(--ui-muted-foreground); }
  .section { margin: var(--space-4) 0 0; font: 500 var(--fs-12)/1.35 var(--font-sans); color: var(--ui-muted-foreground); }
  .dl { width: calc(var(--cw) * 0.62 + 40px); }
  .where { display: flex; flex-wrap: wrap; gap: 3px; justify-content: center; }
</style>
