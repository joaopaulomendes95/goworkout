import { invalid } from '@sveltejs/kit';
import { form, getRequestEvent, query } from '$app/server';
import { apiFetch } from '#lib/server/api';
import { requireToken } from '#lib/server/auth';
import type { BackendUser } from '#lib/types';

export type UpdateProfileInput = {
	username: string;
	email: string;
	bio: string;
};

/** The signed-in user; reuse the session user the hook already loaded when possible. */
export const getProfile = query(async (): Promise<BackendUser> => {
	const locals = getRequestEvent().locals;
	if (locals.user) return locals.user;

	const response = await apiFetch('/users/me', requireToken());
	const data = await response.json().catch(() => ({}));

	if (!response.ok || !data.user) {
		throw new Error('Could not load your profile');
	}

	return data.user as BackendUser;
});

export const updateProfile = form<UpdateProfileInput, { ok: true }>(
	'unchecked',
	async (data, issue) => {
		const username = (data.username ?? '').trim();
		const email = (data.email ?? '').trim();

		if (!username) throw invalid(issue.username('Username is required'));
		if (!email) throw invalid(issue.email('Email is required'));

		const response = await apiFetch('/users/me', requireToken(), {
			method: 'PUT',
			body: JSON.stringify({ username, email, bio: data.bio ?? '' })
		});

		if (!response.ok) {
			const body = await response.json().catch(() => ({}));
			const message = body.error ?? 'Could not save your profile';
			// The API does not say which field conflicted; show one form-level error.
			throw invalid(message);
		}

		const body = await response.json().catch(() => ({}));
		if (body.user) getRequestEvent().locals.user = body.user as BackendUser;

		// Let the form's default refreshAll rerun the layout load too, so the sidebar
		// shows the saved username and email.
		return { ok: true };
	}
);
