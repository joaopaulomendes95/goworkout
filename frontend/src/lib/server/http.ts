import type { BackendUser, BackendWorkout } from '#lib/types';

// Pure HTTP client: no SvelteKit imports, so `node --test` can import it with a plain fetch stub.
// The configured wrapper (with the API_URL from the environment) is `./api.ts`.

const API_TIMEOUT_MS = 10_000;

export async function fetchFrom(
	base: string,
	path: string,
	token?: string,
	init: RequestInit = {}
): Promise<Response> {
	const headers = new Headers(init.headers);
	if (token) headers.set('Authorization', `Bearer ${token}`);
	if (init.body) headers.set('Content-Type', 'application/json');

	return fetch(`${base}${path}`, {
		...init,
		headers,
		signal: init.signal ?? AbortSignal.timeout(API_TIMEOUT_MS)
	});
}

/** Returns the user behind the token, or undefined when the token is invalid or expired. */
export async function userForToken(base: string, token: string): Promise<BackendUser | undefined> {
	const response = await fetchFrom(base, '/users/me', token);
	if (response.status === 401 || response.status === 403) return undefined;
	if (!response.ok) throw new Error(`API error (${response.status}) verifying session.`);
	const data = await response.json();

	return data.user as BackendUser;
}

export async function workoutsForUser(
	base: string,
	token: string,
	limit: number,
	offset = 0
): Promise<BackendWorkout[]> {
	const response = await fetchFrom(base, `/workouts?limit=${limit}&offset=${offset}`, token);
	if (!response.ok) throw new Error(`API error (${response.status}) fetching workouts.`);
	const data = await response.json();

	return Array.isArray(data.workouts) ? (data.workouts as BackendWorkout[]) : [];
}
