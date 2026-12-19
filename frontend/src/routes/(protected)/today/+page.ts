import type { PageLoad } from './$types';
import { getTasks } from '#lib/tasks.remote';
import { getProjects } from '#lib/projects.remote';
import { getLabels } from '#lib/labels.remote';
import { localDateFromISO, todayISO } from '#lib/task-meta';

export const load: PageLoad = async () => {
	const [tasks, projects, labels] = await Promise.all([getTasks(), getProjects(), getLabels()]);
	const serverToday = todayISO();
	return {
		tasks,
		projects,
		labels,
		serverToday,
		serverCompletedToday: tasks
			.filter(
				(task) =>
					task.status === 'done' &&
					task.completed_at !== null &&
					localDateFromISO(task.completed_at) === serverToday
			)
			.map((task) => task.id)
	};
};
