import type { PageServerLoad } from './$types';
import { fetcher } from '#lib/fetcher.ts';
import { API_URL } from '$app/env/private';
import type { Paginated } from '#lib/types/pagination.ts';
import type { StatTrack } from '#lib/types/contentStats.ts';

export const load: PageServerLoad = async ({ url, params, cookies }) => {
	const { userID } = params;
	const page = url.searchParams.get('page') ?? '1';
	const period = url.searchParams.get('period') ?? 'week';
	const artist = url.searchParams.get('artists') ?? '';

	const tracks = await fetcher<Paginated<StatTrack>>(
		`${API_URL}/users/${userID}/stats/tracks/top?period=${period}&page=${page}&artists=${artist}&limit=10`,
		'GET',
		cookies,
		null
	);

	return {
		period,
		tracks,
		page
	};
};
