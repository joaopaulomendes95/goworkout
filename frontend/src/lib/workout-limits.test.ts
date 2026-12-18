import { test } from 'node:test';
import assert from 'node:assert/strict';
import { clampWorkoutLimit, clampWorkoutOffset } from './workout-limits.ts';

test('clamps workout limits the way the API does', () => {
	assert.equal(clampWorkoutLimit('1'), 1);
	assert.equal(clampWorkoutLimit(5), 5);
	assert.equal(clampWorkoutLimit('5'), 5);
	assert.equal(clampWorkoutLimit('200'), 200);
	assert.equal(clampWorkoutLimit('999'), 200);
	assert.equal(clampWorkoutLimit('0'), 20);
	assert.equal(clampWorkoutLimit('-3'), 20);
	assert.equal(clampWorkoutLimit('abc'), 20);
	assert.equal(clampWorkoutLimit('1.5'), 20);
	assert.equal(clampWorkoutLimit(''), 20);
	assert.equal(clampWorkoutLimit(null), 20);
});

test('clamps workout offsets to non-negative integers', () => {
	assert.equal(clampWorkoutOffset('0'), 0);
	assert.equal(clampWorkoutOffset('40'), 40);
	assert.equal(clampWorkoutOffset('-1'), 0);
	assert.equal(clampWorkoutOffset('1.5'), 0);
	assert.equal(clampWorkoutOffset('abc'), 0);
	assert.equal(clampWorkoutOffset(null), 0);
});
