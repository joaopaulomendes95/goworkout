import { invalid } from '@sveltejs/kit';
import { form, query } from '$app/server';
import { apiFetch } from '#lib/server/api';
import { requireToken } from '#lib/server/auth';
import type { Project } from '#lib/types';

type ProjectInput = { name: string; color: string };
type ProjectUpdateInput = ProjectInput & { id: string };
type ProjectField = 'name' | 'color';
type ProjectIssueFactory = Record<ProjectField, (message: string) => Parameters<typeof invalid>[0]>;

function validateProject(data: ProjectInput) {
	const name = (data.name ?? '').trim();
	if (!name) return { ok: false as const, field: 'name' as const, message: 'Name is required' };
	if ([...name].length > 100) {
		return {
			ok: false as const,
			field: 'name' as const,
			message: 'Name must be at most 100 characters'
		};
	}
	const color = (data.color ?? '').trim() || '#6366F1';
	if (!/^#[0-9a-fA-F]{6}$/.test(color)) {
		return { ok: false as const, field: 'color' as const, message: 'Use a hex color like #6366F1' };
	}
	return { ok: true as const, value: { name, color } };
}

function projectIssue(
	issue: ProjectIssueFactory,
	result: Extract<ReturnType<typeof validateProject>, { ok: false }>
) {
	return issue[result.field](result.message);
}

export const getProjects = query(async (): Promise<Project[]> => {
	const response = await apiFetch('/projects', requireToken());
	const data = await response.json().catch(() => ({}));
	if (!response.ok) throw new Error(data.error ?? 'Could not load projects');
	return Array.isArray(data.projects) ? (data.projects as Project[]) : [];
});

export const createProject = form<ProjectInput, { ok: true }>('unchecked', async (data, issue) => {
	const result = validateProject(data);
	if (!result.ok) throw invalid(projectIssue(issue, result));
	const response = await apiFetch('/projects', requireToken(), {
		method: 'POST',
		body: JSON.stringify(result.value)
	});
	if (!response.ok) {
		const body = await response.json().catch(() => ({}));
		throw invalid(body.error ?? 'Could not create the project');
	}
	await getProjects().refresh();
	return { ok: true };
});

export const updateProject = form<ProjectUpdateInput, { ok: true }>(
	'unchecked',
	async (data, issue) => {
		const result = validateProject(data);
		if (!result.ok) throw invalid(projectIssue(issue, result));
		const id = Number(data.id);
		if (!Number.isInteger(id) || id < 1) throw invalid('Invalid project');
		const response = await apiFetch(`/projects/${id}`, requireToken(), {
			method: 'PUT',
			body: JSON.stringify(result.value)
		});
		if (!response.ok) {
			const body = await response.json().catch(() => ({}));
			throw invalid(body.error ?? 'Could not update the project');
		}
		await getProjects().refresh();
		return { ok: true };
	}
);

export const deleteProject = form<{ id: string }, { ok: true }>('unchecked', async (data) => {
	const id = Number(data.id);
	if (!Number.isInteger(id) || id < 1) throw invalid('Invalid project');
	const response = await apiFetch(`/projects/${id}`, requireToken(), { method: 'DELETE' });
	if (!response.ok) {
		const body = await response.json().catch(() => ({}));
		throw invalid(body.error ?? 'Could not delete the project');
	}
	await getProjects().refresh();
	return { ok: true };
});
