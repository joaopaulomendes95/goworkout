import type { PageLoad } from './$types';
import { getTasks } from '#lib/tasks.remote';
import { getProjects } from '#lib/projects.remote';
import { getLabels } from '#lib/labels.remote';

export const load: PageLoad = async () => {
	const [tasks, projects, labels] = await Promise.all([getTasks(), getProjects(), getLabels()]);
	return { tasks, projects, labels };
};
