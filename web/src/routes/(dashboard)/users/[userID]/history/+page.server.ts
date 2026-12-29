import type { PageServerLoad } from './$types';
import { API_URL } from '$app/env/private';
import { fetcher } from '#lib/fetcher.ts';
import type { Paginated } from '#lib/types/pagination.ts';
import type { StatScrobble } from '#lib/types/contentStats.ts';

export const load: PageServerLoad = async ({ url, params, cookies }) => {
	const { userID } = params;
	const page = url.searchParams.get('page') ?? '1';
	const artist = url.searchParams.get('artists') ?? '';
	const tracks = url.searchParams.get('tracks') ?? '';

	const history = await fetcher<Paginated<StatScrobble>>(
		`${API_URL}/users/${userID}/scrobbles/history?artists=${artist}&tracks=${tracks}&page=${page}&period=overall&limit=20`,
		'GET',
		cookies,
		null
	);

	return {
		page,
		history
	};
};
