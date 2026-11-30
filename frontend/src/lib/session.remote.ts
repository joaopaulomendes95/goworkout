import { invalid, redirect } from '@sveltejs/kit';
import { form, getRequestEvent } from '$app/server';
import { apiFetch } from '#lib/server/api';

// Only same-site paths are allowed, so a `redirectTo` cannot send the user to another site.
function safeRedirectTo(value: string | undefined): string {
	if (!value || !value.startsWith('/') || value.startsWith('//')) return '/workouts';
	return value;
}

export type LoginInput = {
	username: string;
	password: string;
	redirectTo: string;
};

export const login = form<LoginInput, void>('unchecked', async (data) => {
	const username = (data.username ?? '').trim();
	const password = data.password ?? '';

	if (!username || !password) throw invalid('Username and password are required.');

	const response = await apiFetch('/tokens/authentication', undefined, {
		method: 'POST',
		body: JSON.stringify({ username, password })
	});

	// The rate limiter answers with plain text, so a failed parse must not throw.
	const result = await response.json().catch(() => ({}) as { error?: string });

	if (!response.ok || !result.auth_token?.token) {
		throw invalid(
			response.status === 429
				? 'Too many attempts. Wait a minute and try again.'
				: result.error || 'Invalid username or password.'
		);
	}

	getRequestEvent().cookies.set('auth_token', result.auth_token.token, {
		path: '/',
		httpOnly: true,
		secure: process.env.NODE_ENV === 'production',
		sameSite: 'strict',
		maxAge: 60 * 60 * 24 // the API's token lifetime
	});

	redirect(303, safeRedirectTo(data.redirectTo));
});

export type RegisterInput = {
	username: string;
	email: string;
	password: string;
	bio: string;
};

export const register = form<RegisterInput, void>('unchecked', async (data, issue) => {
	const username = (data.username ?? '').trim();
	const email = (data.email ?? '').trim();
	const password = data.password ?? '';

	if (!username) throw invalid(issue.username('Username is required'));
	if (!email) throw invalid(issue.email('Email is required'));
	if (!password) throw invalid(issue.password('Password is required'));

	const response = await apiFetch('/users', undefined, {
		method: 'POST',
		body: JSON.stringify({ username, email, password, bio: data.bio ?? '' })
	});

	if (!response.ok) {
		const body = await response.json().catch(() => ({}));
		throw invalid(body.error ?? 'Registration failed. Please try again.');
	}

	redirect(303, '/login?registered=true');
});
