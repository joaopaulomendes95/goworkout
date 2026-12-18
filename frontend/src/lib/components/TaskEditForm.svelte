<script lang="ts">
	import { untrack } from 'svelte';
	import { updateTask } from '#lib/tasks.remote';
	import type { Label, Project, Task } from '#lib/types';
	import { PRIORITY_OPTIONS, RECURRENCE_OPTIONS } from '#lib/task-meta';
	import { focusIssuesOnChange } from '#lib/issue-focus.svelte.ts';
	import Button from './ui/Button.svelte';
	import Field from './Field.svelte';
	import Notice from './Notice.svelte';

	let { task, projects, labels }: { task: Task; projects: Project[]; labels: Label[] } = $props();

	// Seed the remote form for SSR, so saving works without JavaScript.
	const edit = untrack(() => {
		const form = updateTask.for(String(task.id));
		form.fields.id.set(String(task.id));
		form.fields.title.set(task.title);
		form.fields.description.set(task.description);
		form.fields.priority.set(task.priority);
		form.fields.due_date.set(task.due_date ?? '');
		form.fields.recurrence.set(task.recurrence);
		form.fields.project_id.set(task.project_id ? String(task.project_id) : '');
		form.fields.label_ids.set(task.label_ids.map(String));
		return form;
	});

	let formEl = $state<HTMLFormElement | null>(null);
	const allIssues = $derived(edit.fields.allIssues() ?? []);
	const formIssues = $derived(allIssues.filter((issue) => issue.path.length === 0));
	focusIssuesOnChange(
		() => formEl,
		() => allIssues
	);
</script>

<form bind:this={formEl} {...edit} class="space-y-4">
	<input {...edit.fields.id.as('hidden', String(task.id))} />

	{#each formIssues as issue, i (i)}
		<Notice kind="error">{issue.message}</Notice>
	{/each}

	<Field
		label="Title"
		for={`edit-task-title-${task.id}`}
		error={edit.fields.title.issues()?.[0]?.message}
	>
		<input
			{...edit.fields.title.as('text')}
			id={`edit-task-title-${task.id}`}
			required
			maxlength="255"
			class="field-input"
		/>
	</Field>

	<Field label="Description" for={`edit-task-description-${task.id}`}>
		<textarea
			{...edit.fields.description.as('text')}
			id={`edit-task-description-${task.id}`}
			rows="2"
			class="field-textarea"></textarea>
	</Field>

	<div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
		<Field
			label="Due date"
			for={`edit-task-due-${task.id}`}
			error={edit.fields.due_date.issues()?.[0]?.message}
		>
			<input
				{...edit.fields.due_date.as('text')}
				type="date"
				id={`edit-task-due-${task.id}`}
				class="field-input"
			/>
		</Field>

		<Field
			label="Priority"
			for={`edit-task-priority-${task.id}`}
			error={edit.fields.priority.issues()?.[0]?.message}
		>
			<select
				{...edit.fields.priority.as('select')}
				id={`edit-task-priority-${task.id}`}
				class="field-input"
			>
				{#each PRIORITY_OPTIONS as option (option.value)}
					<option value={option.value}>{option.label}</option>
				{/each}
			</select>
		</Field>

		<Field
			label="Project"
			for={`edit-task-project-${task.id}`}
			error={edit.fields.project_id.issues()?.[0]?.message}
		>
			<select
				{...edit.fields.project_id.as('select')}
				id={`edit-task-project-${task.id}`}
				class="field-input"
			>
				<option value="">No project</option>
				{#each projects as project (project.id)}
					<option value={String(project.id)}>{project.name}</option>
				{/each}
			</select>
		</Field>

		<Field
			label="Repeat"
			for={`edit-task-recurrence-${task.id}`}
			error={edit.fields.recurrence.issues()?.[0]?.message}
		>
			<select
				{...edit.fields.recurrence.as('select')}
				id={`edit-task-recurrence-${task.id}`}
				class="field-input"
			>
				{#each RECURRENCE_OPTIONS as option (option.value)}
					<option value={option.value}>{option.label}</option>
				{/each}
			</select>
		</Field>
	</div>

	{#if labels.length > 0}
		<fieldset>
			<legend class="text-foreground mb-1.5 text-sm font-medium">Labels</legend>
			<div class="flex flex-wrap gap-2">
				{#each labels as label (label.id)}
					<label
						class="border-border hover:bg-muted inline-flex cursor-pointer items-center gap-2 rounded-lg border px-2.5 py-1.5 text-xs"
					>
						<input
							{...edit.fields.label_ids.as(
								'checkbox',
								String(label.id),
								task.label_ids.includes(label.id)
							)}
							class="border-input text-primary focus:ring-ring size-4 rounded"
						/>
						<span class="inline-flex items-center gap-1.5">
							<span class="size-2 rounded-full" style:background={label.color}></span>
							{label.name}
						</span>
					</label>
				{/each}
			</div>
		</fieldset>
	{/if}

	<div class="flex justify-end">
		<Button type="submit" size="sm" disabled={edit.pending > 0} aria-busy={edit.pending > 0}>
			{edit.pending > 0 ? 'Saving…' : 'Save changes'}
		</Button>
	</div>
</form>
