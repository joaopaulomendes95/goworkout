<script lang="ts">
	import type { Snippet } from 'svelte';
	import { cn } from '#lib/utils';

	let {
		variant = 'default',
		class: className,
		children
	}: {
		variant?: 'default' | 'primary' | 'success' | 'warning' | 'danger' | 'muted';
		class?: string;
		children: Snippet;
	} = $props();

	const styles = {
		default: 'border-border bg-muted text-muted-foreground',
		primary:
			'border-indigo-200 bg-indigo-50 text-indigo-700 dark:border-indigo-900 dark:bg-indigo-950 dark:text-indigo-300',
		success:
			'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900 dark:bg-emerald-950 dark:text-emerald-300',
		warning:
			'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-900 dark:bg-amber-950 dark:text-amber-300',
		danger:
			'border-red-200 bg-red-50 text-red-700 dark:border-red-900 dark:bg-red-950 dark:text-red-300',
		muted: 'border-transparent bg-transparent text-muted-foreground'
	} as const;
</script>

<span
	class={cn(
		'inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] font-medium',
		styles[variant],
		className
	)}
>
	{@render children()}
</span>
