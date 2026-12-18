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

	const hintId = $derived(`${id}-hint`);
	const errorId = $derived(`${id}-error`);

	// Wire the rendered hint and error into the control's `aria-describedby`, preserving any
	// other described-by ids (for example the native validation message). The control comes
	// from the children snippet, so it is found by its id after mount.
	$effect(() => {
		if (typeof document === 'undefined') return;
		const control = document.getElementById(id);
		if (!control) return;

		const tokens = (control.getAttribute('aria-describedby') ?? '').split(/\s+/).filter(Boolean);
		const next = tokens.filter((token) => token !== hintId && token !== errorId);
		if (hint) next.push(hintId);
		if (error) next.push(errorId);

		if (next.length > 0) control.setAttribute('aria-describedby', next.join(' '));
		else control.removeAttribute('aria-describedby');
	});
</script>

<div class="space-y-1.5">
	<label for={id} class="text-foreground block text-sm font-medium">{label}</label>
	<div>
		{@render children()}
	</div>
	{#if hint}
		<p id={hintId} class="text-muted-foreground text-xs">{hint}</p>
	{/if}
	{#if error}
		<p id={errorId} class="text-destructive text-xs">{error}</p>
	{/if}
</div>
