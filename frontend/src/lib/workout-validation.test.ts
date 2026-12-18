import { test } from 'node:test';
import assert from 'node:assert/strict';
import { characterCount, isIntInRange, parseOptionalNumber } from './workout-validation.ts';

test('parses optional numeric form values', () => {
	assert.equal(parseOptionalNumber(''), null);
	assert.equal(parseOptionalNumber(null), null);
	assert.equal(parseOptionalNumber(undefined), null);
	assert.equal(parseOptionalNumber('5'), 5);
	assert.equal(parseOptionalNumber('1.5'), 1.5);
	assert.ok(Number.isNaN(parseOptionalNumber('abc')));
});

test('checks whole numbers in the PostgreSQL integer range', () => {
	assert.equal(isIntInRange(0, 0), true);
	assert.equal(isIntInRange(2_147_483_647, 0), true);
	assert.equal(isIntInRange(2_147_483_648, 0), false);
	assert.equal(isIntInRange(1.5, 0), false);
	assert.equal(isIntInRange(Number.NaN, 0), false);
	assert.equal(isIntInRange(-1, 0), false);
	assert.equal(isIntInRange(0, 1), false);
});

test('counts characters, not UTF-16 code units', () => {
	assert.equal(characterCount('hello'), 5);
	assert.equal(characterCount('é'), 1);
	assert.equal(characterCount('😀'), 1);
});
