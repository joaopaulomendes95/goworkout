<script lang="ts">
	import type { Snippet } from 'svelte';
	import { cn } from '#lib/utils';

	let {
		class: className,
		children
	}: {
		class?: string;
		children: Snippet;
	} = $props();
</script>

<div
	class={cn('border-border bg-card text-card-foreground rounded-xl border shadow-xs', className)}
>
	{@render children()}
</div>
