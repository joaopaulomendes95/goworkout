import { invalid } from '@sveltejs/kit';
import { form, query } from '$app/server';
import { apiFetch } from '#lib/server/api';
import { requireToken } from '#lib/server/auth';
import type { BackendUser } from '#lib/types';

export type UpdateProfileInput = {
	username: string;
	email: string;
	bio: string;
};

/** The signed-in user, fresh from the API. */
export const getProfile = query(async (): Promise<BackendUser> => {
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
			// The API answers 409 for a taken name or email; point at the right field.
			if (response.status === 409) throw invalid(issue.username(message), issue.email(message));
			throw invalid(message);
		}

		// The header shows the username, and the form shows the saved values.
		await getProfile().refresh();

		return { ok: true };
	}
);
