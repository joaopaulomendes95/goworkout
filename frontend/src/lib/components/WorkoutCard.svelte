<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { BackendWorkout } from '#lib/types';

	let {
		workout,
		children
	}: {
		workout: BackendWorkout;
		children?: Snippet;
	} = $props();
</script>

<div class="rounded-md bg-gray-700 p-4 shadow-sm">
	<h3 class="text-xl font-semibold text-blue-400">{workout.title}</h3>
	<p class="mt-1 text-sm text-gray-300">{workout.description}</p>

	{#if workout.entries && workout.entries.length > 0}
		<div class="mt-3 border-l-2 border-gray-600 pl-4">
			<p class="mb-1 text-sm font-medium text-gray-200">Entries:</p>
			<ul class="list-inside list-disc space-y-1 text-xs">
				{#each workout.entries as entry (entry.id)}
					<li>
						{entry.exercise_name}: {entry.sets} sets
						{#if entry.reps != null}
							of {entry.reps} reps{/if}
						{#if entry.duration_seconds != null}
							for {entry.duration_seconds}s{/if}
						{#if entry.weight != null}
							at {entry.weight}kg{/if}
						{#if entry.notes}
							<span class="text-gray-500 italic">- "{entry.notes}"</span>{/if}
					</li>
				{/each}
			</ul>
		</div>
	{/if}

	{#if children}
		<div class="mt-3">
			{@render children()}
		</div>
	{/if}
</div>
