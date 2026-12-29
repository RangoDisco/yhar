import type { PageServerLoad } from './$types';
import { fetcher } from '#lib/fetcher.ts';
import { API_URL } from '$app/env/private';
import type { Paginated } from '#lib/types/pagination.ts';
import type { StatScrobble, StatTrack, TimelineResult } from '#lib/types/contentStats.ts';

export const load: PageServerLoad = async ({ params, cookies, locals }) => {
	const { userID, trackID } = params;

	const tracks = await fetcher<Paginated<StatTrack>>(
		`${API_URL}/users/${userID}/stats/tracks/top?period=overall&tracks=${trackID}&limit=1`,
		'GET',
		cookies,
		null
	);

	const history = await fetcher<Paginated<StatScrobble>>(
		`${API_URL}/users/${userID}/scrobbles/history?tracks=${trackID}&period=overall&limit=8`,
		'GET',
		cookies,
		null
	);

	const timeline = await fetcher<TimelineResult[]>(
		`${API_URL}/users/${userID}/stats/tracks/${trackID}/timeline?period=year&interval=day`,
		'GET',
		cookies,
		null
	);

	return {
		track: tracks.results[0],
		history,
		user: locals.user,
		timeline
	};
};
