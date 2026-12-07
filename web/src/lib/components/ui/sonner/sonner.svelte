<script>
	import { Toaster as Sonner } from "svelte-sonner";
	import Loader2Icon from '@lucide/svelte/icons/loader-2';
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import OctagonXIcon from '@lucide/svelte/icons/octagon-x';
	import InfoIcon from '@lucide/svelte/icons/info';
	import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';

	// The board switches themes with data-theme on the root, not with the
	// mode store shadcn ships: the caller passes the theme ("light" or "dark"). Sonner's
	// colours come from the generated roles' raw variables, since Tailwind's
	// @theme inline emits no --color-* properties at run time. The caller's
	// toastOptions are merged with these, not put in their place.
	let { theme = "light", style = "", toastOptions = {}, ...restProps } = $props();
	const classes = $derived({ ...(toastOptions.classes || {}), toast: ["cn-toast", toastOptions.classes?.toast].filter(Boolean).join(" ") });
</script>

<Sonner
	{theme}
	class="toaster group"
	style="--normal-bg: var(--ui-popover); --normal-text: var(--ui-popover-foreground); --normal-border: var(--ui-border); {style}"
	toastOptions={{ ...toastOptions, classes }}
	{...restProps}
>
	{#snippet loadingIcon()}
		<Loader2Icon class="size-4 animate-spin" />
	{/snippet}
	{#snippet successIcon()}
		<CircleCheckIcon class="size-4" />
	{/snippet}
	{#snippet errorIcon()}
		<OctagonXIcon class="size-4" />
	{/snippet}
	{#snippet infoIcon()}
		<InfoIcon class="size-4" />
	{/snippet}
	{#snippet warningIcon()}
		<TriangleAlertIcon class="size-4" />
	{/snippet}
</Sonner>