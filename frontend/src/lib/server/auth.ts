import { getRequestEvent } from '$app/server';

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
export function pageLimit(defaultLimit = 20, maxLimit = 200): number {
	const requested = Number(getRequestEvent().url.searchParams.get('limit'));
	return Math.min(Math.max(requested || defaultLimit, defaultLimit), maxLimit);
}
