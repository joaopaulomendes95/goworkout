<script lang="ts">
	import { tick } from 'svelte';
	import EntryRow from '#lib/components/EntryRow.svelte';
	import Field from '#lib/components/Field.svelte';
	import Notice from '#lib/components/Notice.svelte';
	import { focusFirstInvalid } from '#lib/validation';
	import { addWorkout } from '#lib/workouts.remote';

	type EntryFields = (typeof addWorkout.fields.entries)[number];

	// The remote form owns the values; this component only owns how many entry rows exist.
	let rows = $state<number[]>([0]);
	let nextKey = 1;
	let formEl = $state<HTMLFormElement | null>(null);
	let lastFieldIssues = '';

	function addEntryRow() {
		rows.push(nextKey++);
	}

	function removeEntryRow(index: number) {
		const entries = addWorkout.fields.entries;
		const lastIndex = rows.length - 1;
		if (index < 0 || index > lastIndex) return;

		// Remote form values are positional (entries[0], entries[1], ...). Shift the rows
		// after the removed one down and clear the vacated last slot so adding a row later
		// does not resurrect an old value.
		for (let i = index; i < lastIndex; i++) {
			entries[i]!.set(entries[i + 1]!.value() ?? {});
		}
		entries[lastIndex]!.set({});
		rows.splice(index, 1);
	}

	const allIssues = $derived(addWorkout.fields.allIssues() ?? []);
	const formIssues = $derived(allIssues.filter((issue) => issue.path.length === 0));

	$effect(() => {
		const key = allIssues
			.filter((issue) => issue.path.length > 0)
			.map((issue) => `${issue.path.join('.')}:${issue.message}`)
			.join('|');
		if (!key) {
			lastFieldIssues = '';
			return;
		}
		if (key === lastFieldIssues || !formEl) return;
		lastFieldIssues = key;
		tick().then(() => focusFirstInvalid(formEl));
	});
</script>

<form bind:this={formEl} {...addWorkout} class="space-y-4">
	{#each formIssues as issue, i (i)}
		<Notice kind="error">{issue.message}</Notice>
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
