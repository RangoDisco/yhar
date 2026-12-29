import type { PageServerLoad } from './$types';
import { fetcher } from '#lib/fetcher.js';
import { API_URL } from '$app/env/private';
import type { Paginated } from '#lib/types/pagination.js';
import type { StatAlbum } from '#lib/types/contentStats.ts';

export const load: PageServerLoad = async ({ url, params, cookies }) => {
	const { userID } = params;
	const page = url.searchParams.get('page') ?? '1';
	const period = url.searchParams.get('period') ?? 'week';
	const artist = url.searchParams.get('artists');

	let queryUrl = `${API_URL}/users/${userID}/stats/albums/top?period=${period}&page=${page}&limit=10`;

	if (artist != null) {
		queryUrl = queryUrl + `&artists=${artist}`;
	}

	const albums = await fetcher<Paginated<StatAlbum>>(queryUrl, 'GET', cookies, null);

	return {
		period,
		albums,
		page
	};
};
