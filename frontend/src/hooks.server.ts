import type { Handle } from '@sveltejs/kit/hooks';
import { getUserForToken } from '#lib/server/api';

export const handle: Handle = async ({ event, resolve }) => {
	const token = event.cookies.get('auth_token');

	let user;
	let apiReachable = true;

	if (token) {
		try {
			user = await getUserForToken(token);
		} catch (error) {
			// The API is down or restarting. Keep the cookie and render as anonymous, so an
			// API restart neither logs everyone out nor turns every page into a 500.
			console.error('[hooks] could not verify the session:', error);
			apiReachable = false;
		}
	}

	// A cookie alone proves nothing: only a token the API rejects gets cleared.
	if (token && apiReachable && !user) {
		event.cookies.delete('auth_token', { path: '/' });
	}

	event.locals.token = user ? token : undefined;
	event.locals.user = user;
	event.locals.authenticated = !!user;

	return await resolve(event);
};
