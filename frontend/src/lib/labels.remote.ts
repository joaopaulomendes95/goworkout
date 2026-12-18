import { invalid } from '@sveltejs/kit';
import { form, query } from '$app/server';
import { apiFetch } from '#lib/server/api';
import { requireToken } from '#lib/server/auth';
import type { Label } from '#lib/types';

type LabelInput = { name: string; color: string };
type LabelUpdateInput = LabelInput & { id: string };
type LabelField = 'name' | 'color';
type LabelIssueFactory = Record<LabelField, (message: string) => Parameters<typeof invalid>[0]>;

function validateLabel(data: LabelInput) {
	const name = (data.name ?? '').trim();
	if (!name) return { ok: false as const, field: 'name' as const, message: 'Name is required' };
	if ([...name].length > 100) {
		return {
			ok: false as const,
			field: 'name' as const,
			message: 'Name must be at most 100 characters'
		};
	}
	const color = (data.color ?? '').trim() || '#10B981';
	if (!/^#[0-9a-fA-F]{6}$/.test(color)) {
		return { ok: false as const, field: 'color' as const, message: 'Use a hex color like #10B981' };
	}
	return { ok: true as const, value: { name, color } };
}

function labelIssue(
	issue: LabelIssueFactory,
	result: Extract<ReturnType<typeof validateLabel>, { ok: false }>
) {
	return issue[result.field](result.message);
}

export const getLabels = query(async (): Promise<Label[]> => {
	const response = await apiFetch('/labels', requireToken());
	const data = await response.json().catch(() => ({}));
	if (!response.ok) throw new Error(data.error ?? 'Could not load labels');
	return Array.isArray(data.labels) ? (data.labels as Label[]) : [];
});

export const createLabel = form<LabelInput, { ok: true }>('unchecked', async (data, issue) => {
	const result = validateLabel(data);
	if (!result.ok) throw invalid(labelIssue(issue, result));
	const response = await apiFetch('/labels', requireToken(), {
		method: 'POST',
		body: JSON.stringify(result.value)
	});
	if (!response.ok) {
		const body = await response.json().catch(() => ({}));
		throw invalid(body.error ?? 'Could not create the label');
	}
	await getLabels().refresh();
	return { ok: true };
});

export const updateLabel = form<LabelUpdateInput, { ok: true }>(
	'unchecked',
	async (data, issue) => {
		const result = validateLabel(data);
		if (!result.ok) throw invalid(labelIssue(issue, result));
		const id = Number(data.id);
		if (!Number.isInteger(id) || id < 1) throw invalid('Invalid label');
		const response = await apiFetch(`/labels/${id}`, requireToken(), {
			method: 'PUT',
			body: JSON.stringify(result.value)
		});
		if (!response.ok) {
			const body = await response.json().catch(() => ({}));
			throw invalid(body.error ?? 'Could not update the label');
		}
		await getLabels().refresh();
		return { ok: true };
	}
);

export const deleteLabel = form<{ id: string }, { ok: true }>('unchecked', async (data) => {
	const id = Number(data.id);
	if (!Number.isInteger(id) || id < 1) throw invalid('Invalid label');
	const response = await apiFetch(`/labels/${id}`, requireToken(), { method: 'DELETE' });
	if (!response.ok) {
		const body = await response.json().catch(() => ({}));
		throw invalid(body.error ?? 'Could not delete the label');
	}
	await getLabels().refresh();
	return { ok: true };
});
