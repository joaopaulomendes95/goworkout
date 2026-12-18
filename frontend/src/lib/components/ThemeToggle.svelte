<script lang="ts">
	import { Moon, Sun } from '@lucide/svelte';
	import Button from './ui/Button.svelte';

	let dark = $state(false);

	$effect(() => {
		if (typeof document === 'undefined') return;
		dark = document.documentElement.classList.contains('dark');
	});

	function toggle() {
		dark = !dark;
		document.documentElement.classList.toggle('dark', dark);
		try {
			localStorage.setItem('tasknest-theme', dark ? 'dark' : 'light');
		} catch {
			// Storage can be unavailable in private modes; the class still changes for this page.
		}
	}
</script>

<Button
	variant="ghost"
	size="icon"
	onclick={toggle}
	aria-label={dark ? 'Switch to light theme' : 'Switch to dark theme'}
	title={dark ? 'Switch to light theme' : 'Switch to dark theme'}
>
	{#if dark}
		<Sun class="size-4" />
	{:else}
		<Moon class="size-4" />
	{/if}
</Button>
