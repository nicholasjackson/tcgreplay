<script>
	// The board's drawer never scales the board behind it: opening a menu
	// must not re-lay out the mat (fitBoard).
	import { Drawer as DrawerPrimitive } from "vaul-svelte";

	let {
		shouldScaleBackground = false,
		open = $bindable(false),
		activeSnapPoint = $bindable(null),
		...restProps
	} = $props();
</script>

<DrawerPrimitive.Root {shouldScaleBackground} bind:open bind:activeSnapPoint {...restProps} />