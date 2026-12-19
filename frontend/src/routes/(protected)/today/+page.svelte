<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { Inbox } from '@lucide/svelte';
	import type { PageProps } from './$types';
	import Card from '#lib/components/Card.svelte';
	import TaskCard from '#lib/components/TaskCard.svelte';
	import TaskCreateForm from '#lib/components/TaskCreateForm.svelte';
	import { isDueToday, isOverdue, isUpcoming, localDateFromISO, todayISO } from '#lib/task-meta';

	let { data }: PageProps = $props();
	const tasks = $derived(data.tasks);
	const projects = $derived(data.projects);
	const labels = $derived(data.labels);
	const serverCompletedIds = new Set(data.serverCompletedToday);
	let today = $state(untrack(() => data.serverToday));
	let mounted = $state(false);
	onMount(() => {
		today = todayISO();
		mounted = true;
	});

	const openTasks = $derived(tasks.filter((task) => task.status !== 'done'));
	const overdue = $derived(openTasks.filter((task) => isOverdue(task.due_date, today)));
	const dueToday = $derived(openTasks.filter((task) => isDueToday(task.due_date, today)));
	const upcoming = $derived(openTasks.filter((task) => isUpcoming(task.due_date, today)));
	const inProgress = $derived(openTasks.filter((task) => task.status === 'doing'));
	const otherOpen = $derived(
		openTasks.filter(
			(task) =>
				!isOverdue(task.due_date, today) &&
				!isDueToday(task.due_date, today) &&
				!isUpcoming(task.due_date, today)
		)
	);
	const completedToday = $derived(
		tasks.filter((task) => {
			if (task.status !== 'done' || task.completed_at === null) return false;
			return mounted
				? localDateFromISO(task.completed_at) === today
				: serverCompletedIds.has(task.id);
		})
	);
	const stats = $derived([
		{ label: 'Overdue', value: overdue.length },
		{ label: 'Due today', value: dueToday.length },
		{ label: 'In progress', value: inProgress.length },
		{ label: 'Done today', value: completedToday.length }
	]);
	const hasOpenTasks = $derived(openTasks.length > 0);
</script>

<svelte:head>
	<title>Today · TaskNest</title>
</svelte:head>

<div class="space-y-6">
	<div>
		<h1 class="text-2xl font-semibold tracking-tight">Today</h1>
		<p class="text-muted-foreground mt-1 text-sm">A calm overview of what needs your attention.</p>
	</div>

	<div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
		{#each stats as stat (stat.label)}
			<Card class="p-4">
				<p class="text-muted-foreground text-xs font-medium tracking-wide uppercase">
					{stat.label}
				</p>
				<p class="mt-2 text-3xl font-semibold tracking-tight">{stat.value}</p>
			</Card>
		{/each}
	</div>

	<Card class="p-5">
		<div class="mb-4">
			<h2 class="text-lg font-semibold tracking-tight">Quick add</h2>
			<p class="text-muted-foreground text-sm">Capture a task without leaving your day.</p>
		</div>
		<TaskCreateForm {projects} {labels} defaultDue={today} />
	</Card>

	{#if overdue.length > 0}
		<section class="space-y-3">
			<div class="flex items-center gap-2">
				<h2 class="text-destructive text-sm font-semibold tracking-wide uppercase">Overdue</h2>
				<span class="text-muted-foreground text-xs">{overdue.length}</span>
			</div>
			<div class="space-y-3">
				{#each overdue as task (task.id)}
					<TaskCard {task} {projects} {labels} {today} />
				{/each}
			</div>
		</section>
	{/if}

	{#if dueToday.length > 0}
		<section class="space-y-3">
			<div class="flex items-center gap-2">
				<h2 class="text-muted-foreground text-sm font-semibold tracking-wide uppercase">
					Due today
				</h2>
				<span class="text-muted-foreground text-xs">{dueToday.length}</span>
			</div>
			<div class="space-y-3">
				{#each dueToday as task (task.id)}
					<TaskCard {task} {projects} {labels} {today} />
				{/each}
			</div>
		</section>
	{/if}

	{#if upcoming.length > 0}
		<section class="space-y-3">
			<div class="flex items-center gap-2">
				<h2 class="text-muted-foreground text-sm font-semibold tracking-wide uppercase">
					Next 7 days
				</h2>
				<span class="text-muted-foreground text-xs">{upcoming.length}</span>
			</div>
			<div class="space-y-3">
				{#each upcoming as task (task.id)}
					<TaskCard {task} {projects} {labels} {today} />
				{/each}
			</div>
		</section>
	{/if}

	{#if otherOpen.length > 0}
		<section class="space-y-3">
			<div class="flex items-center gap-2">
				<h2 class="text-muted-foreground text-sm font-semibold tracking-wide uppercase">
					Open tasks
				</h2>
				<span class="text-muted-foreground text-xs">{otherOpen.length}</span>
			</div>
			<div class="space-y-3">
				{#each otherOpen as task (task.id)}
					<TaskCard {task} {projects} {labels} {today} />
				{/each}
			</div>
		</section>
	{/if}

	{#if completedToday.length > 0}
		<section class="space-y-3">
			<div class="flex items-center gap-2">
				<h2 class="text-muted-foreground text-sm font-semibold tracking-wide uppercase">
					Done today
				</h2>
				<span class="text-muted-foreground text-xs">{completedToday.length}</span>
			</div>
			<div class="space-y-3">
				{#each completedToday as task (task.id)}
					<TaskCard {task} {projects} {labels} {today} />
				{/each}
			</div>
		</section>
	{/if}

	{#if !hasOpenTasks && completedToday.length === 0}
		<Card class="flex flex-col items-center justify-center gap-2 p-10 text-center">
			<span class="bg-muted text-muted-foreground grid size-10 place-items-center rounded-full">
				<Inbox class="size-5" />
			</span>
			<h2 class="text-base font-semibold">Nothing on your plate today</h2>
			<p class="text-muted-foreground max-w-sm text-sm">
				Add a task above, or give yourself a little breathing room.
			</p>
		</Card>
	{/if}
</div>
