import type { Handle } from '@sveltejs/kit/hooks';
import { ORIGIN } from '$app/env/private';
import { getUserForToken } from '#lib/server/api';

const securityHeaders = {
	'X-Content-Type-Options': 'nosniff',
	'X-Frame-Options': 'DENY',
	'Referrer-Policy': 'strict-origin-when-cross-origin',
	'Permissions-Policy': 'camera=(), microphone=(), geolocation=()',
	'Content-Security-Policy':
		"frame-ancestors 'none'; base-uri 'self'; form-action 'self'; object-src 'none'"
};

export const handle: Handle = async ({ event, resolve }) => {
	event.setHeaders(
		ORIGIN?.startsWith('https://')
			? { ...securityHeaders, 'Strict-Transport-Security': 'max-age=31536000; includeSubDomains' }
			: securityHeaders
	);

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
