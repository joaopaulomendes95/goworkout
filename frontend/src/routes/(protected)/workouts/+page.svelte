<script lang="ts">
	import { resolve } from '$app/paths';
	import Notice from '#lib/components/Notice.svelte';
	import type { PageProps } from './$types';
	import WorkoutCard from '#lib/components/WorkoutCard.svelte';
	import ConfirmDialog from '#lib/components/ConfirmDialog.svelte';
	import { deleteWorkout, getWorkouts } from '#lib/workouts.remote';
	import { MAX_WORKOUT_LIMIT } from '#lib/workout-limits';
	import WorkoutForm from './WorkoutForm.svelte';

	let { data }: PageProps = $props();
	const workouts = $derived(data.workouts);
	const nextPageHref = $derived(
		workouts.offset === 0 && workouts.limit < MAX_WORKOUT_LIMIT
			? resolve(`/(protected)/workouts?limit=${Math.min(workouts.limit + 20, MAX_WORKOUT_LIMIT)}`)
			: resolve(
					`/(protected)/workouts?limit=${workouts.limit}&offset=${workouts.offset + workouts.limit}`
				)
	);

	async function retryWorkouts(reset: () => void) {
		try {
			await getWorkouts({ limit: data.workouts.limit, offset: data.workouts.offset }).refresh();
		} catch {
			// Keep the fallback visible if the retry itself fails.
			return;
		}
		reset();
	}

	// Which workout the dialog is asking about, if any.
	let pendingDelete = $state<{ id: number; title: string } | null>(null);
	let confirmOpen = $state(false);

	// Clear the pending target whenever the dialog closes, including Cancel and Esc.
	$effect(() => {
		if (!confirmOpen) pendingDelete = null;
	});

	// The button is a real submit button, so deleting works without JavaScript. With
	// JavaScript the click is intercepted to confirm first; `requestSubmit()` does not fire
	// `click`, so confirming cannot loop back here.
	function askToDelete(event: MouseEvent, id: number, title: string) {
		event.preventDefault();
		pendingDelete = { id, title };
		confirmOpen = true;
	}

	function confirmDelete() {
		const id = pendingDelete?.id;
		pendingDelete = null;
		if (id === undefined) return;
		const form = document.getElementById(`delete-workout-${id}`);
		if (form instanceof HTMLFormElement) form.requestSubmit();
	}
</script>

<svelte:head>
	<title>Workouts · GoWorkout</title>
</svelte:head>

<div class="space-y-8">
	<h1 class="text-3xl font-bold">Manage Workouts</h1>

	<section class="rounded-lg bg-gray-800 p-6 shadow-md">
		<h2 class="mb-4 text-2xl font-semibold">Your Workouts</h2>

		<svelte:boundary>
			{#snippet failed(error, reset)}
				<Notice kind="error">
					There was a problem showing the list: {error instanceof Error
						? error.message
						: 'unknown error'}
				</Notice>
				<button
					type="button"
					onclick={() => retryWorkouts(reset)}
					class="mt-2 min-h-12 rounded border border-red-400 px-3 text-sm text-red-300 hover:bg-red-900"
				>
					Try again
				</button>
			{/snippet}

			{#if workouts.workouts.length > 0}
				<div class="space-y-4">
					{#each workouts.workouts as workout (workout.id)}
						{@const remove = deleteWorkout.for(String(workout.id))}
						<WorkoutCard {workout}>
							<form id={`delete-workout-${workout.id}`} {...remove}>
								<input {...remove.fields.id.as('hidden', String(workout.id))} />
								<button
									type="submit"
									disabled={remove.pending > 0}
									onclick={(event) => askToDelete(event, workout.id, workout.title)}
									aria-label={`Delete ${workout.title}`}
									class="rounded border border-red-400 px-2 py-1 text-xs text-red-300 hover:bg-red-900 disabled:opacity-50"
								>
									Delete
								</button>
							</form>
						</WorkoutCard>
					{/each}
				</div>
			{:else}
				<p class="text-gray-400">
					You haven't added any workouts yet. Use the form below to add one!
				</p>
			{/if}
		</svelte:boundary>

		{#if workouts.hasMore}
			<a
				href={nextPageHref}
				class="mt-4 inline-flex min-h-12 items-center rounded border border-blue-400 px-3 text-sm text-blue-300 hover:bg-blue-900"
			>
				Load more
			</a>
		{/if}
	</section>

	<section class="rounded-lg bg-gray-800 p-6 shadow-md">
		<h2 class="mb-4 text-2xl font-semibold">Add New Workout</h2>
		<WorkoutForm />
	</section>
</div>

<ConfirmDialog bind:open={confirmOpen} title="Delete workout?" onconfirm={confirmDelete}>
	{pendingDelete ? `"${pendingDelete.title}" will be deleted. This cannot be undone.` : ''}
</ConfirmDialog>
