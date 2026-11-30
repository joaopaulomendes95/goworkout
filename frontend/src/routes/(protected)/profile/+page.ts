import type { PageLoad } from './$types';
import { getProfile } from '#lib/account.remote';

export const load: PageLoad = async () => {
	return { profile: await getProfile() };
};
