import { invalid } from '@sveltejs/kit';
import { form, query } from '$app/server';
import { apiFetch } from '#lib/server/api';
import { requireToken } from '#lib/server/auth';
import { isValidDateString } from '#lib/task-meta';
import type { Task } from '#lib/types';

export type TaskFormInput = {
	title: string;
	description: string;
	priority: string;
	due_date: string;
	recurrence: string;
	project_id: string;
	label_ids: string[];
};

type TaskField =
	'title' | 'description' | 'priority' | 'due_date' | 'recurrence' | 'project_id' | 'label_ids';
type TaskIssueFactory = Record<TaskField, (message: string) => Parameters<typeof invalid>[0]>;

type TaskPayload = {
	title: string;
	description: string;
	priority: string;
	due_date: string | null;
	recurrence: string;
	project_id: number | null;
	label_ids: number[];
};

type ValidationResult =
	| { ok: true; value: TaskPayload; id: number | null }
	| { ok: false; field: TaskField; message: string };

function validateTask(data: TaskFormInput & { id?: string }): ValidationResult {
	const title = (data.title ?? '').trim();
	if (!title) return { ok: false, field: 'title', message: 'Title is required' };
	if ([...title].length > 255) {
		return { ok: false, field: 'title', message: 'Title must be at most 255 characters' };
	}

	const priority = (data.priority ?? 'medium').trim() || 'medium';
	if (!['low', 'medium', 'high'].includes(priority)) {
		return { ok: false, field: 'priority', message: 'Choose a valid priority' };
	}

	const recurrence = (data.recurrence ?? 'none').trim() || 'none';
	if (!['none', 'daily', 'weekly', 'monthly'].includes(recurrence)) {
		return { ok: false, field: 'recurrence', message: 'Choose a valid recurrence' };
	}

	const dueRaw = (data.due_date ?? '').trim();
	if (dueRaw && !isValidDateString(dueRaw)) {
		return { ok: false, field: 'due_date', message: 'Due date must use YYYY-MM-DD' };
	}

	let projectID: number | null = null;
	const projectRaw = (data.project_id ?? '').trim();
	if (projectRaw) {
		projectID = Number(projectRaw);
		if (!Number.isInteger(projectID) || projectID < 1) {
			return { ok: false, field: 'project_id', message: 'Choose a valid project' };
		}
	}

	const rawLabels = Array.isArray(data.label_ids)
		? data.label_ids
		: data.label_ids
			? [data.label_ids]
			: [];
	const labelIDs: number[] = [];
	for (const raw of rawLabels) {
		const value = Number(raw);
		if (!Number.isInteger(value) || value < 1) {
			return { ok: false, field: 'label_ids', message: 'Choose valid labels' };
		}
		if (!labelIDs.includes(value)) labelIDs.push(value);
	}

	let id: number | null = null;
	if ('id' in data && data.id !== undefined) {
		id = Number(data.id);
		if (!Number.isInteger(id) || id < 1) {
			return { ok: false, field: 'title', message: 'Invalid task' };
		}
	}

	return {
		ok: true,
		id,
		value: {
			title,
			description: (data.description ?? '').trim(),
			priority,
			due_date: dueRaw || null,
			recurrence,
			project_id: projectID,
			label_ids: labelIDs
		}
	};
}

function taskError(issue: TaskIssueFactory, result: Extract<ValidationResult, { ok: false }>) {
	return issue[result.field](result.message);
}

// Keep in sync with maxTaskLimit in backend/internal/api/task_api.go.
const TASK_PAGE_SIZE = 1000;

export const getTasks = query(async (): Promise<Task[]> => {
	const token = requireToken();
	const tasks: Task[] = [];
	const seen = new Set<number>();
	for (let offset = 0; ; offset += TASK_PAGE_SIZE) {
		const response = await apiFetch(`/tasks?limit=${TASK_PAGE_SIZE}&offset=${offset}`, token);
		const data = await response.json().catch(() => ({}));
		if (!response.ok) throw new Error(data.error ?? 'Could not load tasks');
		const page = Array.isArray(data.tasks) ? (data.tasks as Task[]) : [];
		let fresh = 0;
		for (const task of page) {
			if (seen.has(task.id)) continue;
			seen.add(task.id);
			tasks.push(task);
			fresh++;
		}
		if (page.length < TASK_PAGE_SIZE || fresh === 0) break;
	}
	return tasks;
});

export const addTask = form<TaskFormInput, { ok: true }>('unchecked', async (data, issue) => {
	const result = validateTask(data);
	if (!result.ok) throw invalid(taskError(issue, result));

	const response = await apiFetch('/tasks', requireToken(), {
		method: 'POST',
		body: JSON.stringify(result.value)
	});
	if (!response.ok) {
		const body = await response.json().catch(() => ({}));
		throw invalid(body.error ?? 'Could not create the task');
	}
	await getTasks().refresh();
	return { ok: true };
});

export type UpdateTaskInput = TaskFormInput & { id: string };

export const updateTask = form<UpdateTaskInput, { ok: true }>('unchecked', async (data, issue) => {
	const result = validateTask(data);
	if (!result.ok) throw invalid(taskError(issue, result));
	if (result.id === null) throw invalid('Invalid task');

	const response = await apiFetch(`/tasks/${result.id}`, requireToken(), {
		method: 'PUT',
		body: JSON.stringify(result.value)
	});
	if (!response.ok) {
		const body = await response.json().catch(() => ({}));
		throw invalid(body.error ?? 'Could not update the task');
	}
	await getTasks().refresh();
	return { ok: true };
});

export const setTaskStatus = form<
	{ id: string; status: string; today: string; expected_due_date: string },
	{ ok: true }
>('unchecked', async (data) => {
	const id = Number(data.id);
	if (!Number.isInteger(id) || id < 1) throw invalid('Invalid task');
	const status = (data.status ?? '').trim();
	if (!['todo', 'doing', 'done'].includes(status)) throw invalid('Invalid status');
	const today = (data.today ?? '').trim();
	if (today && !isValidDateString(today)) throw invalid('Invalid today date');
	const expectedDueDate = (data.expected_due_date ?? '').trim();
	if (expectedDueDate && !isValidDateString(expectedDueDate)) {
		throw invalid('Invalid due date');
	}

	const response = await apiFetch(`/tasks/${id}/status`, requireToken(), {
		method: 'PATCH',
		body: JSON.stringify({ status, today, expected_due_date: expectedDueDate })
	});
	if (!response.ok) {
		const body = await response.json().catch(() => ({}));
		throw invalid(body.error ?? 'Could not update the task');
	}
	await getTasks().refresh();
	return { ok: true };
});

export const deleteTask = form<{ id: string }, { ok: true }>('unchecked', async (data) => {
	const id = Number(data.id);
	if (!Number.isInteger(id) || id < 1) throw invalid('Invalid task');
	const response = await apiFetch(`/tasks/${id}`, requireToken(), { method: 'DELETE' });
	if (!response.ok) {
		const body = await response.json().catch(() => ({}));
		throw invalid(body.error ?? 'Could not delete the task');
	}
	await getTasks().refresh();
	return { ok: true };
});
