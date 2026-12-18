<script lang="ts">
	import { untrack } from 'svelte';
	import { deleteProject, updateProject } from '#lib/projects.remote';
	import type { Project } from '#lib/types';
	import Button from './ui/Button.svelte';
	import Field from './Field.svelte';
	import Notice from './Notice.svelte';

	let { project, taskCount = 0 }: { project: Project; taskCount?: number } = $props();

	const edit = untrack(() => {
		const form = updateProject.for(String(project.id));
		form.fields.id.set(String(project.id));
		form.fields.name.set(project.name);
		form.fields.color.set(project.color);
		return form;
	});
	const remove = untrack(() => deleteProject.for(String(project.id)));

	const allIssues = $derived(edit.fields.allIssues() ?? []);
</script>

<details class="group border-border rounded-lg border p-3">
	<summary class="flex cursor-pointer list-none items-center gap-3">
		<span class="size-3 shrink-0 rounded-full" style:background={project.color}></span>
		<div class="min-w-0 flex-1">
			<p class="truncate text-sm font-medium">{project.name}</p>
			<p class="text-muted-foreground text-xs">{taskCount} {taskCount === 1 ? 'task' : 'tasks'}</p>
		</div>
		<span class="text-muted-foreground group-open:text-foreground text-xs font-medium">Edit</span>
	</summary>
	<div class="border-border mt-3 space-y-3 border-t pt-3">
		{#each allIssues as issue, i (i)}
			<Notice kind="error">{issue.message}</Notice>
		{/each}
		<form {...edit} class="space-y-3">
			<input {...edit.fields.id.as('hidden', String(project.id))} />
			<Field
				label="Name"
				for={`project-name-${project.id}`}
				error={edit.fields.name.issues()?.[0]?.message}
			>
				<input
					{...edit.fields.name.as('text')}
					id={`project-name-${project.id}`}
					required
					maxlength="100"
					class="field-input"
				/>
			</Field>
			<Field
				label="Color"
				for={`project-color-${project.id}`}
				error={edit.fields.color.issues()?.[0]?.message}
			>
				<input
					{...edit.fields.color.as('text')}
					type="color"
					id={`project-color-${project.id}`}
					class="border-input bg-card h-10 w-16 cursor-pointer rounded-lg border p-1"
				/>
			</Field>
			<Button type="submit" size="sm" disabled={edit.pending > 0}>Save</Button>
		</form>
		<form {...remove}>
			<input {...remove.fields.id.as('hidden', String(project.id))} />
			<Button
				type="submit"
				variant="ghost"
				size="sm"
				class="text-destructive hover:bg-destructive/10 hover:text-destructive"
			>
				Delete project
			</Button>
		</form>
	</div>
</details>
