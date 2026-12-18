<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		kind,
		children
	}: {
		kind: 'error' | 'success';
		children: Snippet;
	} = $props();

	const styles = {
		error: 'border-destructive/30 bg-destructive/10 text-destructive',
		success:
			'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900 dark:bg-emerald-950 dark:text-emerald-300'
	} as const;
</script>

<p
	role={kind === 'error' ? 'alert' : 'status'}
	class="rounded-lg border px-3 py-2 text-sm {styles[kind]}"
>
	{@render children()}
</p>
