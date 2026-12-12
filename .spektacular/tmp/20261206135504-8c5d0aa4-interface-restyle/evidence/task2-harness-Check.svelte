<script>
  import * as Drawer from '$lib/components/ui/drawer/index.js';
  import * as Dialog from '$lib/components/ui/dialog/index.js';
  import * as Sheet from '$lib/components/ui/sheet/index.js';
  import * as DropdownMenu from '$lib/components/ui/dropdown-menu/index.js';
  import * as ToggleGroup from '$lib/components/ui/toggle-group/index.js';
  import * as Item from '$lib/components/ui/item/index.js';
  import * as Alert from '$lib/components/ui/alert/index.js';
  import * as Sidebar from '$lib/components/ui/sidebar/index.js';
  import * as ButtonGroup from '$lib/components/ui/button-group/index.js';
  import { Toggle } from '$lib/components/ui/toggle/index.js';
  import { Input } from '$lib/components/ui/input/index.js';
  import { Slider } from '$lib/components/ui/slider/index.js';
  import { ScrollArea } from '$lib/components/ui/scroll-area/index.js';
  import { Progress } from '$lib/components/ui/progress/index.js';
  import { Toaster } from '$lib/components/ui/sonner/index.js';
  import { Button } from '$lib/components/ui/button/index.js';
  import { toast } from 'svelte-sonner';
  let drawer = $state(false);
  let dialog = $state(false);
  let sheet = $state(false);
  let closes = $state([]);
  let v = $state(3);
  let theme = $state('light');
  window.toastIt = (t) => toast(t);
  window.setTheme = (t) => { theme = t; document.documentElement.dataset.theme = t; };
</script>
<Toaster {theme} />
<div style="padding:8px; display:flex; flex-wrap:wrap; gap:8px">
  <Button id="open-drawer" onclick={() => (drawer = true)}>Open drawer</Button>
  <Button id="open-dialog" onclick={() => (dialog = true)}>Open dialog</Button>
  <Button id="open-sheet" onclick={() => (sheet = true)}>Open sheet</Button>
  <DropdownMenu.Root>
    <DropdownMenu.Trigger>{#snippet child({ props })}<Button {...props} id="menu">Menu</Button>{/snippet}</DropdownMenu.Trigger>
    <DropdownMenu.Content>
      <DropdownMenu.Item>Deck list</DropdownMenu.Item>
      <DropdownMenu.CheckboxItem checked>Prize reminders</DropdownMenu.CheckboxItem>
      <DropdownMenu.Group><DropdownMenu.GroupHeading>Interface</DropdownMenu.GroupHeading>
        <DropdownMenu.RadioGroup value="light"><DropdownMenu.RadioItem value="light">Light</DropdownMenu.RadioItem></DropdownMenu.RadioGroup></DropdownMenu.Group>
      <DropdownMenu.Sub><DropdownMenu.SubTrigger>Timeline</DropdownMenu.SubTrigger><DropdownMenu.SubContent><DropdownMenu.Item>Hide timeline</DropdownMenu.Item></DropdownMenu.SubContent></DropdownMenu.Sub>
    </DropdownMenu.Content>
  </DropdownMenu.Root>
  <Toggle id="toggle">Poisoned</Toggle>
  <ToggleGroup.Root type="multiple"><ToggleGroup.Item value="a" id="tgi">Asleep</ToggleGroup.Item></ToggleGroup.Root>
  <ButtonGroup.Root><Button variant="outline">−10</Button><Input id="input" aria-label="Damage total" value="10" /><Button variant="outline">+10</Button></ButtonGroup.Root>
  <Item.Root><Item.Content><Item.Title>Lucario</Item.Title></Item.Content></Item.Root>
  <Alert.Root><Alert.Title>Attach</Alert.Title></Alert.Root>
  <div style="width:200px"><Slider id="slider" type="single" bind:value={v} max={10} /></div>
  <Progress value={40} />
  <ScrollArea style="height:40px;width:100px"><p>a</p><p>b</p><p>c</p></ScrollArea>
  <div style="height:160px;width:200px"><Sidebar.Provider style="min-height:0"><Sidebar.Root collapsible="none"><Sidebar.Header><Sidebar.Input id="sinput" aria-label="Filter" /></Sidebar.Header><Sidebar.Content><Sidebar.Menu><Sidebar.MenuItem><Sidebar.MenuButton id="sbtn">Line</Sidebar.MenuButton></Sidebar.MenuItem></Sidebar.Menu></Sidebar.Content></Sidebar.Root></Sidebar.Provider></div>
</div>
<p id="closes">{closes.join(',')}</p>
<Drawer.Root bind:open={drawer} onOpenChange={(o) => !o && (closes = [...closes, 'drawer'])}>
  <Drawer.Content aria-label="Check drawer">
    <Drawer.Header id="drawer-head" style="touch-action:none"><Drawer.Title>Makuhita</Drawer.Title></Drawer.Header>
    <div style="height:300px">body</div>
    <Drawer.Close id="drawer-close" aria-label="Close">✕</Drawer.Close>
  </Drawer.Content>
</Drawer.Root>
<Dialog.Root bind:open={dialog}><Dialog.Content><Dialog.Title>Dialog</Dialog.Title></Dialog.Content></Dialog.Root>
<Sheet.Root bind:open={sheet}><Sheet.Content side="bottom"><Sheet.Title>Sheet</Sheet.Title></Sheet.Content></Sheet.Root>
