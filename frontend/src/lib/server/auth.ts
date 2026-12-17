import { getRequestEvent } from '$app/server';
import { clampWorkoutLimit, clampWorkoutOffset } from '#lib/workout-limits';

/**
 * The current session token. Remote functions read it here instead of receiving it as an
 * argument, so it never leaves the server.
 */
export function requireToken(): string {
	const value = getRequestEvent().cookies.get('auth_token');

	if (!value) {
		// The (protected) layout redirects before this; a missing token means the session
		// expired in between.
		throw new Error('Not authenticated');
	}

	return value;
}

/** The `?limit=` of the current request, clamped to what a page can render. */
export function pageLimit(): number {
	return clampWorkoutLimit(getRequestEvent().url.searchParams.get('limit'));
}

/** The `?offset=` of the current request. */
export function pageOffset(): number {
	return clampWorkoutOffset(getRequestEvent().url.searchParams.get('offset'));
}
