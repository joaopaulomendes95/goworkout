<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { CalendarDays, FolderOpen, ListTodo, User } from '@lucide/svelte';
	import { cn } from '#lib/utils';

	let { mobile = false }: { mobile?: boolean } = $props();

	const items = [
		{
			href: resolve('/(protected)/today'),
			label: 'Today',
			path: '/today',
			icon: CalendarDays
		},
		{
			href: resolve('/(protected)/tasks'),
			label: 'Tasks',
			path: '/tasks',
			icon: ListTodo
		},
		{
			href: resolve('/(protected)/projects'),
			label: 'Projects & labels',
			path: '/projects',
			icon: FolderOpen
		},
		{
			href: resolve('/(protected)/profile'),
			label: 'Profile',
			path: '/profile',
			icon: User
		}
	];
</script>

<nav aria-label="Primary" class={mobile ? 'flex gap-1 overflow-x-auto pb-1' : 'space-y-1'}>
	{#each items as item (item.path)}
		{@const active =
			page.url.pathname === item.path || page.url.pathname.startsWith(`${item.path}/`)}
		<a
			href={item.href}
			aria-current={active ? 'page' : undefined}
			class={cn(
				'inline-flex items-center gap-2 rounded-lg px-3 py-2 text-sm font-medium whitespace-nowrap transition-colors',
				active
					? 'bg-secondary text-secondary-foreground'
					: 'text-muted-foreground hover:bg-muted hover:text-foreground'
			)}
		>
			<item.icon class="size-4 shrink-0" />
			{item.label}
		</a>
	{/each}
</nav>
