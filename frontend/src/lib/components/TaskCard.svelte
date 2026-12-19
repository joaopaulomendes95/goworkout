<script lang="ts">
	import { untrack } from 'svelte';
	import { CalendarDays, Repeat } from '@lucide/svelte';
	import { deleteTask, setTaskStatus } from '#lib/tasks.remote';
	import type { Label, Project, Task } from '#lib/types';
	import { STATUS_OPTIONS, formatDueDate, isOverdue, todayISO } from '#lib/task-meta';
	import { cn } from '#lib/utils';
	import Badge from './Badge.svelte';
	import Card from './Card.svelte';
	import ConfirmDialog from './ConfirmDialog.svelte';
	import Notice from './Notice.svelte';
	import TaskEditForm from './TaskEditForm.svelte';
	import { buttonVariants } from './ui/button';

	let {
		task,
		projects,
		labels,
		today
	}: { task: Task; projects: Project[]; labels: Label[]; today: string } = $props();

	const statusForms = untrack(() =>
		STATUS_OPTIONS.map((option) => ({
			...option,
			form: setTaskStatus.for(`${task.id}:${option.value}`)
		}))
	);
	const remove = untrack(() => deleteTask.for(String(task.id)));

	let confirmOpen = $state(false);

	const project = $derived(projects.find((item) => item.id === task.project_id) ?? null);
	const taskLabels = $derived(labels.filter((label) => task.label_ids.includes(label.id)));
	const overdue = $derived(task.status !== 'done' && isOverdue(task.due_date, today));
	const statusMessages = $derived([
		...new Set(
			statusForms.flatMap((option) =>
				(option.form.fields.allIssues() ?? []).map((issue) => issue.message)
			)
		)
	]);

	const priorityVariant = {
		low: 'default',
		medium: 'warning',
		high: 'danger'
	} as const;

	function refreshToday(event: MouseEvent) {
		const button = event.currentTarget;
		if (!(button instanceof HTMLElement)) return;
		const input = button
			.closest('form')
			?.querySelector<HTMLInputElement>('input[data-today-input]');
		if (input) input.value = todayISO();
	}

	function askDelete(event: MouseEvent) {
		event.preventDefault();
		confirmOpen = true;
	}

	function confirmDelete() {
		const form = document.getElementById(`delete-task-${task.id}`);
		if (form instanceof HTMLFormElement) form.requestSubmit();
	}
</script>

<Card class="p-4">
	<div class="flex items-start justify-between gap-3">
		<div class="min-w-0 flex-1 space-y-1.5">
			<div class="flex flex-wrap items-center gap-2">
				<h3
					class={cn(
						'text-foreground text-sm font-semibold',
						task.status === 'done' && 'text-muted-foreground line-through'
					)}
				>
					{task.title}
				</h3>
				<Badge variant={priorityVariant[task.priority]}>{task.priority}</Badge>
				{#if task.recurrence !== 'none'}
					<Badge variant="muted">
						<Repeat class="size-3" />
						{task.recurrence}
					</Badge>
				{/if}
			</div>

			{#if task.description}
				<p class="text-muted-foreground text-sm">{task.description}</p>
			{/if}

			<div class="text-muted-foreground flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
				{#if task.due_date}
					<span
						class={cn('inline-flex items-center gap-1', overdue && 'text-destructive font-medium')}
					>
						<CalendarDays class="size-3.5" />
						{formatDueDate(task.due_date)}{#if overdue}
							· Overdue{/if}
					</span>
				{/if}
				{#if project}
					<span class="inline-flex items-center gap-1.5">
						<span class="size-2 rounded-full" style:background={project.color}></span>
						{project.name}
					</span>
				{/if}
				{#each taskLabels as label (label.id)}
					<Badge variant="muted">
						<span class="size-1.5 rounded-full" style:background={label.color}></span>
						{label.name}
					</Badge>
				{/each}
			</div>
		</div>
	</div>

	<div class="border-border mt-3 flex flex-wrap items-center justify-between gap-2 border-t pt-3">
		<div
			role="group"
			aria-label={`Status for ${task.title}`}
			class="border-border bg-muted/50 inline-flex items-center gap-0.5 rounded-lg border p-0.5"
		>
			{#each statusForms as option (option.value)}
				<form {...option.form}>
					<input {...option.form.fields.id.as('hidden', String(task.id))} />
					<input {...option.form.fields.status.as('hidden', option.value)} />
					<input {...option.form.fields.today.as('hidden', today)} data-today-input />
					<input {...option.form.fields.expected_due_date.as('hidden', task.due_date ?? '')} />
					<button
						type="submit"
						onclick={refreshToday}
						disabled={option.form.pending > 0}
						aria-pressed={task.status === option.value}
						class={cn(
							'rounded-md px-2 py-1 text-xs font-medium transition-colors disabled:opacity-50',
							task.status === option.value
								? 'bg-card text-foreground shadow-xs'
								: 'text-muted-foreground hover:text-foreground'
						)}
					>
						{option.label}
					</button>
				</form>
			{/each}
		</div>

		<details class="group w-full">
			<summary
				class={buttonVariants({
					variant: 'ghost',
					size: 'sm',
					class: 'cursor-pointer list-none'
				})}
			>
				Edit details
			</summary>
			<div class="border-border mt-3 space-y-3 border-t pt-3">
				<TaskEditForm {task} {projects} {labels} />
				<form id={`delete-task-${task.id}`} {...remove}>
					<input {...remove.fields.id.as('hidden', String(task.id))} />
					<button
						type="submit"
						onclick={askDelete}
						class={buttonVariants({
							variant: 'ghost',
							size: 'sm',
							class: 'text-destructive hover:bg-destructive/10 hover:text-destructive'
						})}
					>
						Delete task
					</button>
				</form>
			</div>
		</details>
	</div>

	{#if statusMessages.length > 0}
		<div class="mt-3 space-y-2">
			{#each statusMessages as message (message)}
				<Notice kind="error">{message}</Notice>
			{/each}
		</div>
	{/if}
</Card>

<ConfirmDialog bind:open={confirmOpen} title="Delete task?" onconfirm={confirmDelete}>
	"{task.title}" will be deleted. This cannot be undone.
</ConfirmDialog>
