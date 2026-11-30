<script lang="ts">
	import Field from './Field.svelte';
	import { addWorkout } from '#lib/workouts.remote';

	type EntryFields = (typeof addWorkout.fields.entries)[number];

	let {
		fields,
		index,
		onRemove
	}: {
		fields: EntryFields;
		index: number;
		onRemove: () => void;
	} = $props();
</script>

<fieldset class="relative min-w-0 space-y-2 rounded-md border border-gray-700 p-3">
	<legend class="px-1 text-sm font-medium text-gray-200">Entry {index + 1}</legend>
	<button
		type="button"
		onclick={onRemove}
		aria-label={`Remove entry ${index + 1}`}
		class="absolute top-1 right-1 rounded bg-red-700 px-2 py-1 text-xs text-white hover:bg-red-600"
	>
		×
	</button>

	<Field
		label="Exercise Name"
		for={`entry_name_${index}`}
		error={fields.exercise_name.issues()?.[0]?.message}
	>
		<input
			{...fields.exercise_name.as('text')}
			id={`entry_name_${index}`}
			required
			maxlength="255"
			class="field-input"
			placeholder="Bench Press"
		/>
	</Field>

	<div class="grid grid-cols-2 gap-2 md:grid-cols-3">
		<Field label="Sets" for={`entry_sets_${index}`} error={fields.sets.issues()?.[0]?.message}>
			<input
				{...fields.sets.as('number')}
				id={`entry_sets_${index}`}
				min="1"
				required
				class="field-input"
				placeholder="3"
			/>
		</Field>
		<Field
			label="Reps (optional)"
			for={`entry_reps_${index}`}
			error={fields.reps.issues()?.[0]?.message}
		>
			<input
				{...fields.reps.as('number')}
				id={`entry_reps_${index}`}
				min="0"
				class="field-input"
				placeholder="10"
			/>
		</Field>
		<Field
			label="Duration (s, optional)"
			for={`entry_duration_${index}`}
			error={fields.duration_seconds.issues()?.[0]?.message}
		>
			<input
				{...fields.duration_seconds.as('number')}
				id={`entry_duration_${index}`}
				min="0"
				class="field-input"
				placeholder="e.g. 60"
			/>
		</Field>
	</div>

	<Field
		label="Weight (kg, optional)"
		for={`entry_weight_${index}`}
		error={fields.weight.issues()?.[0]?.message}
	>
		<input
			{...fields.weight.as('number')}
			id={`entry_weight_${index}`}
			step="any"
			min="0"
			max="999.99"
			class="field-input"
			placeholder="60.5"
		/>
	</Field>

	<Field label="Notes" for={`entry_notes_${index}`} error={fields.notes.issues()?.[0]?.message}>
		<input
			{...fields.notes.as('text')}
			id={`entry_notes_${index}`}
			class="field-input"
			placeholder="e.g., Tempo 2-0-1-0"
		/>
	</Field>
</fieldset>
