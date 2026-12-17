export const DEFAULT_WORKOUT_LIMIT = 20;
export const MAX_WORKOUT_LIMIT = 200;

/** Matches the API: a whole number from 1 to 200; missing or invalid values use 20. */
export function clampWorkoutLimit(raw: unknown): number {
	const text = raw === null || raw === undefined ? '' : String(raw);
	const value = /^[0-9]+$/.test(text) ? Number(text) : NaN;
	if (!Number.isInteger(value) || value < 1) return DEFAULT_WORKOUT_LIMIT;
	return Math.min(value, MAX_WORKOUT_LIMIT);
}
