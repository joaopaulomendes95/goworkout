import { test } from 'node:test';
import assert from 'node:assert/strict';
import { userForToken } from './http.ts';

const API = 'http://api.test';

function stubFetch(impl: () => Promise<Response>) {
	globalThis.fetch = impl as typeof fetch;
}

test('returns the user for a token the API accepts', async () => {
	stubFetch(async () => new Response(JSON.stringify({ user: { id: 1, username: 'alice' } })));

	const user = await userForToken(API, 'good-token');

	assert.equal(user?.username, 'alice');
});

test('treats a rejected token as logged out', async () => {
	stubFetch(async () => new Response('{"error":"invalid token"}', { status: 401 }));

	assert.equal(await userForToken(API, 'stale-token'), undefined);
});

test('treats a forbidden token as logged out', async () => {
	stubFetch(async () => new Response('{"error":"forbidden"}', { status: 403 }));

	assert.equal(await userForToken(API, 'forbidden-token'), undefined);
});

test('throws on a server error instead of logging the user out', async () => {
	stubFetch(async () => new Response('{"error":"database down"}', { status: 500 }));

	await assert.rejects(userForToken(API, 'good-token'), /API error \(500\) verifying session/);
});

test('throws when the API cannot be reached', async () => {
	// The hook depends on this: a thrown error means "API down", which must not be
	// mistaken for "invalid token" and clear the user's cookie.
	stubFetch(async () => {
		throw new TypeError('fetch failed');
	});

	await assert.rejects(userForToken(API, 'good-token'));
});
