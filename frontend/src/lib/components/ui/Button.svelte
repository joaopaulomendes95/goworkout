<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLButtonAttributes } from 'svelte/elements';
	import { buttonVariants } from './button';

	let {
		variant = 'primary',
		size = 'default',
		class: className,
		children,
		...rest
	}: Omit<HTMLButtonAttributes, 'class'> & {
		variant?: 'primary' | 'secondary' | 'outline' | 'ghost' | 'destructive';
		size?: 'default' | 'sm' | 'icon';
		class?: string | undefined;
		children: Snippet;
	} = $props();
</script>

<button {...rest} class={buttonVariants({ variant, size, class: className })}>
	{@render children()}
</button>
