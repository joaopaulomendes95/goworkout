<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { Inbox, LayoutGrid, List } from '@lucide/svelte';
	import type { PageProps } from './$types';
	import Card from '#lib/components/Card.svelte';
	import TaskCard from '#lib/components/TaskCard.svelte';
	import TaskCreateForm from '#lib/components/TaskCreateForm.svelte';
	import { buttonVariants } from '#lib/components/ui/button';
	import { STATUS_OPTIONS, todayISO } from '#lib/task-meta';

	let { data }: PageProps = $props();
	const tasks = $derived(data.tasks);
	const projects = $derived(data.projects);
	const labels = $derived(data.labels);
	const view = $derived(page.url.searchParams.get('view') === 'board' ? 'board' : 'list');
	let today = $state(untrack(() => data.serverToday));
	onMount(() => {
		today = todayISO();
	});

	const columns = $derived(
		STATUS_OPTIONS.map((status) => ({
			...status,
			tasks: tasks.filter((task) => task.status === status.value)
		}))
	);
</script>

<svelte:head>
	<title>Tasks · TaskNest</title>
</svelte:head>

<div class="space-y-6">
	<div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
		<div>
			<h1 class="text-2xl font-semibold tracking-tight">Tasks</h1>
			<p class="text-muted-foreground mt-1 text-sm">
				{tasks.length}
				{tasks.length === 1 ? 'task' : 'tasks'} in your workspace.
			</p>
		</div>
		<div class="border-border bg-card inline-flex items-center gap-1 rounded-lg border p-1">
			<a
				href={resolve('/(protected)/tasks')}
				class={buttonVariants({ variant: view === 'list' ? 'secondary' : 'ghost', size: 'sm' })}
				aria-current={view === 'list' ? 'page' : undefined}
			>
				<List class="size-4" />
				List
			</a>
			<a
				href={resolve('/(protected)/tasks?view=board')}
				class={buttonVariants({ variant: view === 'board' ? 'secondary' : 'ghost', size: 'sm' })}
				aria-current={view === 'board' ? 'page' : undefined}
			>
				<LayoutGrid class="size-4" />
				Board
			</a>
		</div>
	</div>

	<Card class="p-5">
		<div class="mb-4">
			<h2 class="text-lg font-semibold tracking-tight">New task</h2>
			<p class="text-muted-foreground text-sm">Set a deadline, priority, project or label.</p>
		</div>
		<TaskCreateForm {projects} {labels} defaultDue={today} />
	</Card>

	{#if tasks.length === 0}
		<Card class="flex flex-col items-center justify-center gap-2 p-10 text-center">
			<span class="bg-muted text-muted-foreground grid size-10 place-items-center rounded-full">
				<Inbox class="size-5" />
			</span>
			<h2 class="text-base font-semibold">No tasks yet</h2>
			<p class="text-muted-foreground max-w-sm text-sm">
				Add your first task above to start planning.
			</p>
		</Card>
	{:else if view === 'board'}
		<div class="grid gap-4 lg:grid-cols-3">
			{#each columns as column (column.value)}
				<section class="border-border bg-muted/30 rounded-xl border p-3">
					<div class="mb-3 flex items-center justify-between px-1">
						<h2 class="text-sm font-semibold">{column.label}</h2>
						<span class="bg-card text-muted-foreground rounded-full px-2 py-0.5 text-xs">
							{column.tasks.length}
						</span>
					</div>
					<div class="space-y-3">
						{#each column.tasks as task (task.id)}
							<TaskCard {task} {projects} {labels} {today} />
						{:else}
							<p
								class="border-border text-muted-foreground rounded-lg border border-dashed p-4 text-center text-xs"
							>
								No tasks here.
							</p>
						{/each}
					</div>
				</section>
			{/each}
		</div>
	{:else}
		<div class="space-y-3">
			{#each tasks as task (task.id)}
				<TaskCard {task} {projects} {labels} {today} />
			{/each}
		</div>
	{/if}
</div>
