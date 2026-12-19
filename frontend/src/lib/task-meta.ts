import type { TaskPriority, TaskRecurrence, TaskStatus } from '#lib/types';

export const STATUS_OPTIONS: { value: TaskStatus; label: string }[] = [
	{ value: 'todo', label: 'To do' },
	{ value: 'doing', label: 'In progress' },
	{ value: 'done', label: 'Done' }
];

export const PRIORITY_OPTIONS: { value: TaskPriority; label: string }[] = [
	{ value: 'low', label: 'Low' },
	{ value: 'medium', label: 'Medium' },
	{ value: 'high', label: 'High' }
];

export const RECURRENCE_OPTIONS: { value: TaskRecurrence; label: string }[] = [
	{ value: 'none', label: 'Does not repeat' },
	{ value: 'daily', label: 'Daily' },
	{ value: 'weekly', label: 'Weekly' },
	{ value: 'monthly', label: 'Monthly' }
];

function dateParts(value: string): [number, number, number] {
	return [Number(value.slice(0, 4)), Number(value.slice(5, 7)), Number(value.slice(8, 10))];
}

export function isValidDateString(value: string): boolean {
	if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false;
	const [year, month, day] = dateParts(value);
	const date = new Date(Date.UTC(year, month - 1, day));
	return (
		date.getUTCFullYear() === year && date.getUTCMonth() === month - 1 && date.getUTCDate() === day
	);
}

export function todayISO(now: Date = new Date()): string {
	const year = now.getFullYear();
	const month = String(now.getMonth() + 1).padStart(2, '0');
	const day = String(now.getDate()).padStart(2, '0');
	return `${year}-${month}-${day}`;
}

/** The local calendar day of an ISO timestamp, such as completed_at. */
export function localDateFromISO(value: string): string {
	const date = new Date(value);
	return Number.isNaN(date.getTime()) ? '' : todayISO(date);
}

export function formatDueDate(value: string): string {
	const [, month, day] = dateParts(value);
	const months = [
		'Jan',
		'Feb',
		'Mar',
		'Apr',
		'May',
		'Jun',
		'Jul',
		'Aug',
		'Sep',
		'Oct',
		'Nov',
		'Dec'
	];
	return `${months[month - 1] ?? ''} ${day}`;
}

export function isDueToday(value: string | null, today: string): boolean {
	return value === today;
}

export function isOverdue(value: string | null, today: string): boolean {
	return value !== null && value < today;
}

export function isUpcoming(value: string | null, today: string): boolean {
	return value !== null && value > today && value <= addDays(today, 7);
}

export function addDays(value: string, days: number): string {
	const [year, month, day] = dateParts(value);
	const date = new Date(Date.UTC(year, month - 1, day + days));
	return date.toISOString().slice(0, 10);
}
