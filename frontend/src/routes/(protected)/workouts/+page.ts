import type { PageLoad } from './$types';
import { getWorkouts } from '#lib/workouts.remote';

// A universal load: during SSR the query runs in-process, and a client-side navigation
// calls it over the wire. Either way the page component gets plain data, so the list is in
// the HTML (and works without JavaScript).
export const load: PageLoad = async ({ url }) => {
	const limit = Math.min(Math.max(Number(url.searchParams.get('limit')) || 20, 20), 200);
	return { workouts: await getWorkouts(limit) };
};
