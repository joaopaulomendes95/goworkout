import { test } from 'node:test';
import assert from 'node:assert/strict';
import { safeRedirectTo } from './redirect.ts';

test('keeps same-site redirect paths', () => {
	assert.equal(safeRedirectTo('/profile'), '/profile');
	assert.equal(safeRedirectTo('/workouts?limit=40'), '/workouts?limit=40');
});

test('rejects off-site redirect forms', () => {
	for (const value of ['https://evil.example', '//evil.example', '/\\evil.example', '/\nevil']) {
		assert.equal(safeRedirectTo(value), '/workouts', value);
	}
	assert.equal(safeRedirectTo(undefined), '/workouts');
});
