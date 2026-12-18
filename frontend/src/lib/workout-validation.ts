export const MAX_WORKOUT_INT = 2_147_483_647;

/** Form fields arrive as strings; an empty input means "not set". */
export function parseOptionalNumber(value: unknown): number | null {
	if (value === '' || value === null || value === undefined) return null;
	return Number(value);
}

export function isIntInRange(value: number, min: number): boolean {
	return Number.isInteger(value) && value >= min && value <= MAX_WORKOUT_INT;
}

/** Count Unicode code points, matching PostgreSQL VARCHAR length counting. */
export function characterCount(value: string): number {
	return [...value].length;
}
