import { invalid } from '@sveltejs/kit';
import { form, query } from '$app/server';
import { apiFetch, getUserWorkouts } from '#lib/server/api';
import { pageLimit, requireToken } from '#lib/server/auth';
import type { BackendWorkout, RemoteFormEntry } from '#lib/types';

/** Form fields arrive as strings; an empty input means "not set". */
function toNumberOrNull(value: unknown): number | null {
	if (value === '' || value === null || value === undefined) return null;
	const parsed = Number(value);
	return Number.isFinite(parsed) ? parsed : null;
}

const DEFAULT_LIMIT = 20;
const MAX_LIMIT = 200;

export interface WorkoutsPage {
	workouts: BackendWorkout[];
	limit: number;
	hasMore: boolean;
}

/** The user's newest `limit` workouts with their entries. */
export const getWorkouts = query('unchecked', async (limit: number): Promise<WorkoutsPage> => {
	const clamped = Math.min(Math.max(Number(limit) || DEFAULT_LIMIT, DEFAULT_LIMIT), MAX_LIMIT);
	// One extra row tells us whether another page exists, without a count query.
	const rows = await getUserWorkouts(requireToken(), clamped + 1);

	return { workouts: rows.slice(0, clamped), limit: clamped, hasMore: rows.length > clamped };
});

export type AddWorkoutInput = {
	title: string;
	description: string;
	duration_minutes: number;
	calories_burned: number;
	entries: RemoteFormEntry[];
};

/** Creates a workout from the form's nested fields, then refreshes the list in place. */
export const addWorkout = form<AddWorkoutInput, { ok: true }>('unchecked', async (data, issue) => {
	const title = (data.title ?? '').trim();
	const description = (data.description ?? '').trim();

	if (!title) throw invalid(issue.title('Title is required'));
	if (title.length > 255) throw invalid(issue.title('Title must be at most 255 characters'));

	const durationMinutes = Number(data.duration_minutes);
	const caloriesBurned = Number(data.calories_burned);

	if (!Number.isFinite(durationMinutes) || durationMinutes < 0) {
		throw invalid(issue.duration_minutes('Duration must be zero or more minutes'));
	}
	if (!Number.isFinite(caloriesBurned) || caloriesBurned < 0) {
		throw invalid(issue.calories_burned('Calories cannot be negative'));
	}

	const entries = (Array.isArray(data.entries) ? data.entries : []).map((entry, index) => {
		// The issue proxy always has an entry for a submitted row.
		const rowIssue = issue.entries[index]!;
		const name = (entry.exercise_name ?? '').trim();
		const sets = Number(entry.sets);
		const reps = toNumberOrNull(entry.reps);
		const duration = toNumberOrNull(entry.duration_seconds);
		const weight = toNumberOrNull(entry.weight);

		if (!name) throw invalid(rowIssue.exercise_name('Exercise name is required'));
		if (!Number.isFinite(sets) || sets < 1) {
			throw invalid(rowIssue.sets('At least one set'));
		}
		// Mirrors the database constraint: exactly one of reps or duration.
		if ((reps === null) === (duration === null)) {
			throw invalid(rowIssue.reps('Enter reps or a duration, not both'));
		}
		if (weight !== null && (!Number.isFinite(weight) || weight < 0 || weight > 999.99)) {
			throw invalid(rowIssue.weight('Weight must be between 0 and 999.99'));
		}

		return {
			exercise_name: name,
			sets,
			reps,
			duration_seconds: duration,
			weight,
			notes: entry.notes ?? '',
			order_index: index + 1
		};
	});

	if (entries.length === 0) throw invalid('Add at least one entry');

	const response = await apiFetch('/workouts', requireToken(), {
		method: 'POST',
		body: JSON.stringify({
			title,
			description,
			duration_minutes: durationMinutes,
			calories_burned: caloriesBurned,
			entries
		})
	});

	if (!response.ok) {
		const body = await response.json().catch(() => ({}));
		throw invalid(body.error ?? 'Could not save the workout');
	}

	// The refreshed list travels back with this response, so the client needs no second call.
	await getWorkouts(pageLimit(DEFAULT_LIMIT, MAX_LIMIT)).refresh();

	return { ok: true };
});

export type DeleteWorkoutInput = { id: string };

/** Deletes one workout; `.for(id)` in the page keeps one instance per card. */
export const deleteWorkout = form<DeleteWorkoutInput, { ok: true }>('unchecked', async ({ id }) => {
	const response = await apiFetch(`/workouts/${encodeURIComponent(id)}`, requireToken(), {
		method: 'DELETE'
	});

	if (!response.ok) {
		const body = await response.json().catch(() => ({}));
		throw invalid(body.error ?? 'Could not delete the workout');
	}

	await getWorkouts(pageLimit(DEFAULT_LIMIT, MAX_LIMIT)).refresh();

	return { ok: true };
});
