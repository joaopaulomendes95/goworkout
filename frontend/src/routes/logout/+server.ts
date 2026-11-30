import { redirect } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { apiFetch } from '#lib/server/api';

export const POST: RequestHandler = async ({ cookies, locals }) => {
	// Revoke the token on the API too, so it cannot be reused after logout.
	if (locals.token) {
		await apiFetch('/tokens/authentication', locals.token, { method: 'DELETE' }).catch(() => {});
	}

	cookies.delete('auth_token', { path: '/' });

	throw redirect(303, '/login');
};
