import type { PageLoad } from './$types';
import { getWorkouts } from '#lib/workouts.remote';
import { clampWorkoutLimit, clampWorkoutOffset } from '#lib/workout-limits';

// A universal load: during SSR the query runs in-process, and a client-side navigation
// calls it over the wire. Either way the page component gets plain data, so the list is in
// the HTML (and works without JavaScript).
export const load: PageLoad = async ({ url }) => {
	const limit = clampWorkoutLimit(url.searchParams.get('limit'));
	const offset = clampWorkoutOffset(url.searchParams.get('offset'));
	return { workouts: await getWorkouts({ limit, offset }) };
};
