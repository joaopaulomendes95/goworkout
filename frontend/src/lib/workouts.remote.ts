import { invalid } from '@sveltejs/kit';
import { form, query } from '$app/server';
import { apiFetch, getUserWorkouts } from '#lib/server/api';
import { pageLimit, pageOffset, requireToken } from '#lib/server/auth';
import type { BackendWorkout, RemoteFormEntry } from '#lib/types';
import { clampWorkoutLimit, clampWorkoutOffset } from '#lib/workout-limits';
import { characterCount, isIntInRange, parseOptionalNumber } from '#lib/workout-validation';

export interface WorkoutsPage {
	workouts: BackendWorkout[];
	limit: number;
	offset: number;
	hasMore: boolean;
}

export interface GetWorkoutsInput {
	limit: number;
	offset?: number;
}

/** The user's newest `limit` workouts from `offset`, with their entries. */
export const getWorkouts = query(
	'unchecked',
	async ({ limit, offset = 0 }: GetWorkoutsInput): Promise<WorkoutsPage> => {
		const clamped = clampWorkoutLimit(limit);
		const clampedOffset = clampWorkoutOffset(offset);
		// One extra row tells us whether another page exists, without a count query.
		const rows = await getUserWorkouts(requireToken(), clamped + 1, clampedOffset);

		return {
			workouts: rows.slice(0, clamped),
			limit: clamped,
			offset: clampedOffset,
			hasMore: rows.length > clamped
		};
	}
);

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
	if (characterCount(title) > 255) {
		throw invalid(issue.title('Title must be at most 255 characters'));
	}

	const durationMinutes = Number(data.duration_minutes);
	const caloriesBurned = Number(data.calories_burned);

	if (!isIntInRange(durationMinutes, 0)) {
		throw invalid(
			issue.duration_minutes('Duration must be a whole number of minutes, zero or more')
		);
	}
	if (!isIntInRange(caloriesBurned, 0)) {
		throw invalid(issue.calories_burned('Calories must be a whole number, zero or more'));
	}

	const entries = (Array.isArray(data.entries) ? data.entries : []).map((entry, index) => {
		// The issue proxy always has an entry for a submitted row.
		const rowIssue = issue.entries[index]!;
		const name = (entry.exercise_name ?? '').trim();
		const sets = Number(entry.sets);
		const reps = parseOptionalNumber(entry.reps);
		const duration = parseOptionalNumber(entry.duration_seconds);
		const weight = parseOptionalNumber(entry.weight);

		if (!name) throw invalid(rowIssue.exercise_name('Exercise name is required'));
		if (characterCount(name) > 255) {
			throw invalid(rowIssue.exercise_name('Exercise name must be at most 255 characters'));
		}
		if (!isIntInRange(sets, 1)) {
			throw invalid(rowIssue.sets('At least one whole set'));
		}
		if (reps !== null && !isIntInRange(reps, 0)) {
			throw invalid(rowIssue.reps('Reps must be a whole number, zero or more'));
		}
		if (duration !== null && !isIntInRange(duration, 0)) {
			throw invalid(
				rowIssue.duration_seconds('Duration must be a whole number of seconds, zero or more')
			);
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
	await getWorkouts({ limit: pageLimit(), offset: pageOffset() }).refresh();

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

	await getWorkouts({ limit: pageLimit(), offset: pageOffset() }).refresh();

	return { ok: true };
});
