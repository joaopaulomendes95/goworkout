import { tick } from 'svelte';
import { focusFirstInvalid } from './validation';

type Issue = { path: Array<string | number>; message: string };

/** Focus the first invalid field after a remote form reports field issues. */
export function focusIssuesOnChange(
	getForm: () => HTMLFormElement | null,
	getIssues: () => Issue[]
): void {
	let lastKey = '';

	$effect(() => {
		const key = getIssues()
			.filter((issue) => issue.path.length > 0)
			.map((issue) => `${issue.path.join('.')}:${issue.message}`)
			.join('|');
		const form = getForm();
		if (!key) {
			lastKey = '';
			return;
		}
		if (key === lastKey || !form) return;
		lastKey = key;
		tick().then(() => focusFirstInvalid(form));
	});
}
