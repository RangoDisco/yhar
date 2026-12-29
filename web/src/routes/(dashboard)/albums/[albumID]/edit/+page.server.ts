import type { PageServerLoad } from './$types';
import { fetcher } from '#lib/fetcher.ts';
import { API_URL } from '$app/env/private';
import type { Album } from '#lib/types/content.ts';

export const load: PageServerLoad = async ({ params, cookies }) => {
	const { albumID } = params;
	const album = await fetcher<Album>(`${API_URL}/albums/${albumID}`, 'GET', cookies, null);

	return {
		album
	};
};
