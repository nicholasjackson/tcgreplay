<script>
	import { Drawer as DrawerPrimitive } from "vaul-svelte";
	import { cn } from "$lib/utils.js";

	// The close control reaches a fingertip's 44px under a coarse pointer,
	// as the dialog's and sheet's close buttons do.
	let { ref = $bindable(null), class: className, ...restProps } = $props();
</script>

<DrawerPrimitive.Close
	bind:ref
	data-slot="drawer-close"
	class={cn("pointer-coarse:min-h-(--touch-target) pointer-coarse:min-w-(--touch-target)", className)}
	{...restProps}
/>
