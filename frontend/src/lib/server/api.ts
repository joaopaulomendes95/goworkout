import { API_URL } from '$app/env/private';
import { fetchFrom, userForToken, workoutsForUser } from './http';

// The configured client: the only place that knows where the API lives.

export function apiFetch(path: string, token?: string, init: RequestInit = {}) {
	return fetchFrom(API_URL, path, token, init);
}

export function getUserForToken(token: string) {
	return userForToken(API_URL, token);
}

export function getUserWorkouts(token: string, limit: number, offset = 0) {
	return workoutsForUser(API_URL, token, limit, offset);
}
