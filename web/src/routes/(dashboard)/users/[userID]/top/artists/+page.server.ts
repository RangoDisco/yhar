import type { PageServerLoad } from './$types';
import { fetcher } from '#lib/fetcher.ts';
import { API_URL } from '$app/env/private';
import type { Paginated } from '#lib/types/pagination.ts';
import type { StatArtist } from '#lib/types/contentStats.ts';

export const load: PageServerLoad = async ({ url, params, cookies }) => {
	const { userID } = params;
	const page = url.searchParams.get('page') ?? '1';
	const period = url.searchParams.get('period') ?? 'week';

	const artists = await fetcher<Paginated<StatArtist>>(
		`${API_URL}/users/${userID}/stats/artists/top?period=${period}&page=${page}&limit=10`,
		'GET',
		cookies,
		null
	);

	return {
		period,
		artists,
		page
	};
};
