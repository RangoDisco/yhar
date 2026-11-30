import type { PageServerLoad } from './$types';
import { fetcher } from '#lib/fetcher.js';
import { API_URL } from '$app/env/private';
import type { Paginated } from '#lib/types/pagination.js';
import type { Album, TimelineResult, Track } from '#lib/types/content.js';

export const load: PageServerLoad = async ({ params, cookies, locals }) => {
	const { userID, albumID } = params;
	const albums = await fetcher<Paginated<Album>>(
		`${API_URL}/users/${userID}/stats/albums/top?&period=overall&albums=${albumID}&limit=1`,
		'GET',
		cookies,
		null
	);

	const tracks = await fetcher<Paginated<Track>>(
		`${API_URL}/users/${userID}/stats/tracks/top?period=overall&albums=${albumID}&limit=10`,
		'GET',
		cookies,
		null
	);

	const timeline = await fetcher<TimelineResult[]>(
		`${API_URL}/users/${userID}/stats/albums/${albumID}/timeline?period=year&interval=day`,
		'GET',
		cookies,
		null
	);

	const yearlyScrobbleCount = timeline.reduce(
		(n, { listenedCount }) => n + (listenedCount || 0),
		0
	);

	return {
		album: albums.results[0] ?? null,
		tracks,
		user: locals.user,
		timeline,
		yearlyScrobbleCount,
	};
};
