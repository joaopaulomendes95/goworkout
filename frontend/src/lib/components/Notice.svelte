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
		error: 'border-red-600 bg-red-700 text-red-100',
		success: 'border-green-600 bg-green-700 text-green-100'
	} as const;
</script>

<p
	role={kind === 'error' ? 'alert' : 'status'}
	class="mb-3 rounded border px-4 py-3 {styles[kind]}"
>
	{@render children()}
</p>
