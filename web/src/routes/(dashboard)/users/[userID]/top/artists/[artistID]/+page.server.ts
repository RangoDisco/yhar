import type { PageServerLoad } from './$types';
import { fetcher } from '#lib/fetcher.ts';
import { API_URL } from '$app/env/private';
import type { Paginated } from '#lib/types/pagination.ts';
import type {
	StatAlbum,
	StatArtist,
	StatScrobble,
	StatTrack,
	TimelineResult
} from '#lib/types/contentStats.ts';

export const load: PageServerLoad = async ({ params, cookies, locals }) => {
	const { userID, artistID } = params;

	// TODO: change
	const artists = await fetcher<Paginated<StatArtist>>(
		`${API_URL}/users/${userID}/stats/artists/top?period=overall&artists=${artistID}&limit=1`,
		'GET',
		cookies,
		null
	);

	const albums = await fetcher<Paginated<StatAlbum>>(
		`${API_URL}/users/${userID}/stats/albums/top?&period=overall&artists=${artistID}&limit=9`,
		'GET',
		cookies,
		null
	);
	const tracks = await fetcher<Paginated<StatTrack>>(
		`${API_URL}/users/${userID}/stats/tracks/top?period=overall&artists=${artistID}&limit=6`,
		'GET',
		cookies,
		null
	);

	const history = await fetcher<Paginated<StatScrobble>>(
		`${API_URL}/users/${userID}/scrobbles/history?artists=${artistID}&period=overall&limit=8`,
		'GET',
		cookies,
		null
	);

	const timeline = await fetcher<TimelineResult[]>(
		`${API_URL}/users/${userID}/stats/artists/${artistID}/timeline?period=year&interval=day`,
		'GET',
		cookies,
		null
	);

	const yearlyScrobbleCount = timeline.reduce(
		(n, { listenedCount }) => n + (listenedCount || 0),
		0
	);

	return {
		artist: artists.results[0],
		albums,
		tracks,
		history,
		user: locals.user,
		timeline,
		yearlyScrobbleCount
	};
};
