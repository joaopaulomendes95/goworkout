import type { PageLoad } from './$types';
import { getTasks } from '#lib/tasks.remote';
import { getProjects } from '#lib/projects.remote';
import { getLabels } from '#lib/labels.remote';

export const load: PageLoad = async () => {
	const [projects, labels, tasks] = await Promise.all([getProjects(), getLabels(), getTasks()]);
	return { projects, labels, tasks };
};
