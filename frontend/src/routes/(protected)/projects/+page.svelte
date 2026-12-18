<script lang="ts">
	import type { PageProps } from './$types';
	import Card from '#lib/components/Card.svelte';
	import Field from '#lib/components/Field.svelte';
	import Notice from '#lib/components/Notice.svelte';
	import ProjectRow from '#lib/components/ProjectRow.svelte';
	import LabelRow from '#lib/components/LabelRow.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import { createProject } from '#lib/projects.remote';
	import { createLabel } from '#lib/labels.remote';

	let { data }: PageProps = $props();
	const projects = $derived(data.projects);
	const labels = $derived(data.labels);
	const tasks = $derived(data.tasks);

	const projectCounts = $derived(
		new Map(
			projects.map((project) => [
				project.id,
				tasks.filter((task) => task.project_id === project.id).length
			])
		)
	);
	const labelCounts = $derived(
		new Map(
			labels.map((label) => [
				label.id,
				tasks.filter((task) => task.label_ids.includes(label.id)).length
			])
		)
	);
	const projectIssues = $derived(
		(createProject.fields.allIssues() ?? []).filter((issue) => issue.path.length === 0)
	);
	const labelIssues = $derived(
		(createLabel.fields.allIssues() ?? []).filter((issue) => issue.path.length === 0)
	);
</script>

<svelte:head>
	<title>Projects & labels · TaskNest</title>
</svelte:head>

<div class="space-y-6">
	<div>
		<h1 class="text-2xl font-semibold tracking-tight">Projects & labels</h1>
		<p class="text-muted-foreground mt-1 text-sm">Organize tasks into a few calm groups.</p>
	</div>

	<div class="grid gap-6 lg:grid-cols-2">
		<Card class="p-5">
			<div class="mb-4">
				<h2 class="text-lg font-semibold tracking-tight">Projects</h2>
				<p class="text-muted-foreground text-sm">Goals or areas with their own color.</p>
			</div>

			{#each projectIssues as issue, i (i)}
				<Notice kind="error">{issue.message}</Notice>
			{/each}

			<form {...createProject} class="mb-4 grid gap-3 sm:grid-cols-[1fr_auto_auto] sm:items-end">
				<Field
					label="New project"
					for="new-project-name"
					error={createProject.fields.name.issues()?.[0]?.message}
				>
					<input
						{...createProject.fields.name.as('text')}
						id="new-project-name"
						required
						maxlength="100"
						class="field-input"
						placeholder="e.g. Home"
					/>
				</Field>
				<Field label="Color" for="new-project-color">
					<input
						{...createProject.fields.color.as('text', '#6366F1')}
						type="color"
						id="new-project-color"
						class="border-input bg-card h-10 w-14 cursor-pointer rounded-lg border p-1"
					/>
				</Field>
				<Button type="submit" disabled={createProject.pending > 0}>Add</Button>
			</form>

			<div class="space-y-2">
				{#each projects as project (project.id)}
					<ProjectRow {project} taskCount={projectCounts.get(project.id) ?? 0} />
				{:else}
					<p
						class="border-border text-muted-foreground rounded-lg border border-dashed p-4 text-center text-xs"
					>
						No projects yet.
					</p>
				{/each}
			</div>
		</Card>

		<Card class="p-5">
			<div class="mb-4">
				<h2 class="text-lg font-semibold tracking-tight">Labels</h2>
				<p class="text-muted-foreground text-sm">Small tags such as Errands or Focus.</p>
			</div>

			{#each labelIssues as issue, i (i)}
				<Notice kind="error">{issue.message}</Notice>
			{/each}

			<form {...createLabel} class="mb-4 grid gap-3 sm:grid-cols-[1fr_auto_auto] sm:items-end">
				<Field
					label="New label"
					for="new-label-name"
					error={createLabel.fields.name.issues()?.[0]?.message}
				>
					<input
						{...createLabel.fields.name.as('text')}
						id="new-label-name"
						required
						maxlength="100"
						class="field-input"
						placeholder="e.g. Errands"
					/>
				</Field>
				<Field label="Color" for="new-label-color">
					<input
						{...createLabel.fields.color.as('text', '#10B981')}
						type="color"
						id="new-label-color"
						class="border-input bg-card h-10 w-14 cursor-pointer rounded-lg border p-1"
					/>
				</Field>
				<Button type="submit" disabled={createLabel.pending > 0}>Add</Button>
			</form>

			<div class="space-y-2">
				{#each labels as label (label.id)}
					<LabelRow {label} taskCount={labelCounts.get(label.id) ?? 0} />
				{:else}
					<p
						class="border-border text-muted-foreground rounded-lg border border-dashed p-4 text-center text-xs"
					>
						No labels yet.
					</p>
				{/each}
			</div>
		</Card>
	</div>
</div>
