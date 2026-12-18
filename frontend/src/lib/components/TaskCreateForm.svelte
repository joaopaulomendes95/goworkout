<script lang="ts">
	import { addTask } from '#lib/tasks.remote';
	import type { Label, Project } from '#lib/types';
	import { PRIORITY_OPTIONS, RECURRENCE_OPTIONS } from '#lib/task-meta';
	import { focusIssuesOnChange } from '#lib/issue-focus.svelte.ts';
	import Button from './ui/Button.svelte';
	import Field from './Field.svelte';
	import Notice from './Notice.svelte';

	let {
		projects,
		labels,
		defaultDue = ''
	}: { projects: Project[]; labels: Label[]; defaultDue?: string } = $props();

	let formEl = $state<HTMLFormElement | null>(null);
	const allIssues = $derived(addTask.fields.allIssues() ?? []);
	const formIssues = $derived(allIssues.filter((issue) => issue.path.length === 0));
	focusIssuesOnChange(
		() => formEl,
		() => allIssues
	);
</script>

<form bind:this={formEl} {...addTask} class="space-y-4">
	{#each formIssues as issue, i (i)}
		<Notice kind="error">{issue.message}</Notice>
	{/each}

	<Field label="Title" for="new-task-title" error={addTask.fields.title.issues()?.[0]?.message}>
		<input
			{...addTask.fields.title.as('text')}
			id="new-task-title"
			required
			maxlength="255"
			class="field-input"
			placeholder="What needs doing?"
		/>
	</Field>

	<Field label="Description" for="new-task-description">
		<textarea
			{...addTask.fields.description.as('text')}
			id="new-task-description"
			rows="2"
			class="field-textarea"
			placeholder="Optional details"></textarea>
	</Field>

	<div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
		<Field
			label="Due date"
			for="new-task-due"
			error={addTask.fields.due_date.issues()?.[0]?.message}
		>
			<input
				{...addTask.fields.due_date.as('text', defaultDue)}
				type="date"
				id="new-task-due"
				class="field-input"
			/>
		</Field>

		<Field
			label="Priority"
			for="new-task-priority"
			error={addTask.fields.priority.issues()?.[0]?.message}
		>
			<select
				{...addTask.fields.priority.as('select', 'medium')}
				id="new-task-priority"
				class="field-input"
			>
				{#each PRIORITY_OPTIONS as option (option.value)}
					<option value={option.value}>{option.label}</option>
				{/each}
			</select>
		</Field>

		<Field
			label="Project"
			for="new-task-project"
			error={addTask.fields.project_id.issues()?.[0]?.message}
		>
			<select
				{...addTask.fields.project_id.as('select', '')}
				id="new-task-project"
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
			for="new-task-recurrence"
			error={addTask.fields.recurrence.issues()?.[0]?.message}
		>
			<select
				{...addTask.fields.recurrence.as('select', 'none')}
				id="new-task-recurrence"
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
							{...addTask.fields.label_ids.as('checkbox', String(label.id), false)}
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
		<Button type="submit" disabled={addTask.pending > 0} aria-busy={addTask.pending > 0}>
			{addTask.pending > 0 ? 'Adding…' : 'Add task'}
		</Button>
	</div>
</form>
