<script lang="ts">
	import EntryRow from '#lib/components/EntryRow.svelte';
	import Field from '#lib/components/Field.svelte';
	import { addWorkout } from '#lib/workouts.remote';

	type EntryFields = (typeof addWorkout.fields.entries)[number];

	// The remote form owns the values; this component only owns how many entry rows exist.
	let rows = $state<number[]>([0]);
	let nextKey = 1;

	function addEntryRow() {
		rows.push(nextKey++);
	}

	function removeEntryRow(index: number) {
		rows.splice(index, 1);
	}

	const issues = $derived(addWorkout.fields.allIssues() ?? []);
</script>

<form {...addWorkout} class="space-y-4">
	{#each issues as issue (issue.path.join('.'))}
		<p role="alert" class="rounded bg-red-900 p-2 text-sm text-red-300">
			{issue.path.length > 0 ? `${issue.path.join('.')}: ` : ''}{issue.message}
		</p>
	{/each}

	<Field label="Title" for="title" error={addWorkout.fields.title.issues()?.[0]?.message}>
		<input
			{...addWorkout.fields.title.as('text')}
			id="title"
			required
			maxlength="255"
			class="field-input"
			placeholder="e.g., Morning Strength"
		/>
	</Field>

	<Field label="Description" for="description">
		<input
			{...addWorkout.fields.description.as('text')}
			id="description"
			required
			class="field-input"
			placeholder="e.g., Full body workout"
		/>
	</Field>

	<div class="grid grid-cols-1 gap-4 md:grid-cols-2">
		<Field
			label="Duration (minutes)"
			for="duration_minutes"
			error={addWorkout.fields.duration_minutes.issues()?.[0]?.message}
		>
			<input
				{...addWorkout.fields.duration_minutes.as('number')}
				id="duration_minutes"
				min="0"
				required
				class="field-input"
				placeholder="60"
			/>
		</Field>
		<Field
			label="Calories Burned"
			for="calories_burned"
			error={addWorkout.fields.calories_burned.issues()?.[0]?.message}
		>
			<input
				{...addWorkout.fields.calories_burned.as('number')}
				id="calories_burned"
				min="0"
				required
				class="field-input"
				placeholder="300"
			/>
		</Field>
	</div>

	<h3 class="border-t border-gray-700 pt-4 text-xl font-semibold">Entries</h3>

	<div class="space-y-3">
		{#each rows as row, index (row)}
			{@const entryFields = addWorkout.fields.entries[index] as EntryFields}
			<EntryRow fields={entryFields} {index} onRemove={() => removeEntryRow(index)} />
		{/each}
	</div>

	<button
		type="button"
		onclick={addEntryRow}
		class="min-h-12 rounded border border-blue-400 px-3 py-1 text-sm text-blue-400 hover:bg-blue-900 hover:text-blue-300"
	>
		+ Add Entry Row
	</button>

	<div class="pt-4">
		<button
			type="submit"
			disabled={addWorkout.pending > 0}
			aria-busy={addWorkout.pending > 0}
			class="rounded-md bg-blue-600 px-4 py-2 font-medium text-white hover:bg-blue-700 disabled:opacity-60"
		>
			{addWorkout.pending > 0 ? 'Saving…' : 'Save Workout'}
		</button>
	</div>
</form>
