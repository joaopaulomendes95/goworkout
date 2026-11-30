<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		label,
		for: id,
		hint,
		error,
		children
	}: {
		label: string;
		for: string;
		hint?: string | undefined;
		error?: string | undefined;
		children: Snippet;
	} = $props();

	// A control that sets a hint also sets aria-describedby="{id}-hint" on itself.
	const hintId = $derived(`${id}-hint`);
</script>

<div>
	<label for={id} class="block text-sm font-medium text-gray-300">{label}</label>
	<div class="mt-1">
		{@render children()}
	</div>
	{#if hint}
		<p id={hintId} class="mt-1 text-xs text-gray-400">{hint}</p>
	{/if}
	{#if error}
		<p class="mt-1 text-sm text-red-400">{error}</p>
	{/if}
</div>
