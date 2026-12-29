import type { PageServerLoad } from './$types';
import { fetcher } from '#lib/fetcher.ts';
import { API_URL } from '$app/env/private';
import type { Artist } from '#lib/types/content.ts';

export const load: PageServerLoad = async ({ params, cookies }) => {
	const { artistID } = params;
	const artist = await fetcher<Artist>(`${API_URL}/artists/${artistID}`, 'GET', cookies, null);

	return {
		artist
	};
};
