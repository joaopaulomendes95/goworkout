import { invalid, redirect } from '@sveltejs/kit';
import { dev } from '$app/env';
import { ORIGIN } from '$app/env/private';
import { form, getRequestEvent } from '$app/server';
import { apiFetch } from '#lib/server/api';
import { safeRedirectTo } from '#lib/server/redirect';

function clientIPHeaders(): { 'X-Tasknest-Client-IP': string } {
	return { 'X-Tasknest-Client-IP': getRequestEvent().getClientAddress() };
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
		headers: clientIPHeaders(),
		body: JSON.stringify({ username, password })
	});

	// A rate-limit or error response may not carry JSON, so a failed parse must not throw.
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
		secure: ORIGIN ? ORIGIN.startsWith('https://') : !dev,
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
	const passwordBytes = new TextEncoder().encode(password).length;
	if ([...password].length < 8) {
		throw invalid(issue.password('Password must be at least 8 characters long'));
	}
	if (passwordBytes > 72) {
		throw invalid(issue.password('Password must be at most 72 bytes long'));
	}

	const response = await apiFetch('/users', undefined, {
		method: 'POST',
		headers: clientIPHeaders(),
		body: JSON.stringify({ username, email, password, bio: data.bio ?? '' })
	});

	if (!response.ok) {
		const body = await response.json().catch(() => ({}));
		throw invalid(body.error ?? 'Registration failed. Please try again.');
	}

	redirect(303, '/login?registered=true');
});
