import { test } from 'node:test';
import assert from 'node:assert/strict';
import {
	addDays,
	formatDueDate,
	isDueToday,
	isOverdue,
	isUpcoming,
	isValidDateString,
	localDateFromISO,
	todayISO
} from './task-meta.ts';

test('validates calendar dates strictly', () => {
	assert.equal(isValidDateString('2026-02-28'), true);
	assert.equal(isValidDateString('2026-02-29'), false);
	assert.equal(isValidDateString('2026-13-01'), false);
	assert.equal(isValidDateString('tomorrow'), false);
});

test('formats dates without timezone drift', () => {
	assert.equal(formatDueDate('2026-12-20'), 'Dec 20');
	assert.equal(formatDueDate('2026-01-01'), 'Jan 1');
});

test('classifies due dates against today', () => {
	const today = '2026-12-18';
	assert.equal(isDueToday(today, today), true);
	assert.equal(isOverdue('2026-12-17', today), true);
	assert.equal(isOverdue(today, today), false);
	assert.equal(isUpcoming('2026-12-25', today), true);
	assert.equal(isUpcoming('2026-12-26', today), false);
	assert.equal(isUpcoming(null, today), false);
	assert.equal(addDays(today, 7), '2026-12-25');
	assert.match(todayISO(), /^\d{4}-\d{2}-\d{2}$/);
});

test('uses the local calendar day, not UTC', () => {
	const previousTZ = process.env.TZ;
	process.env.TZ = 'America/Los_Angeles';
	try {
		// 02:30 UTC on Jun 3 is 19:30 on Jun 2 in Los Angeles.
		assert.equal(todayISO(new Date('2026-06-03T02:30:00Z')), '2026-06-02');
		assert.equal(localDateFromISO('2026-06-03T02:30:00Z'), '2026-06-02');
		assert.equal(todayISO(new Date('2026-06-03T08:30:00Z')), '2026-06-03');
	} finally {
		if (previousTZ === undefined) delete process.env.TZ;
		else process.env.TZ = previousTZ;
	}
});
