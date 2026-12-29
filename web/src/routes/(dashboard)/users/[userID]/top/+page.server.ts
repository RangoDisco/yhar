import type { PageServerLoad } from './$types';
import { API_URL } from '$app/env/private';
import { fetcher } from '#lib/fetcher.ts';
import type { Paginated } from '#lib/types/pagination.ts';
import type {
	StatAlbum,
	StatArtist,
	AvgDailyScrobbles,
	StatScrobble,
	TimelineResult,
	TotalDistinctCount,
	TotalScrobbleDurationAndCount,
	StatTrack
} from '#lib/types/contentStats.ts';
import { Period } from '#lib/types/period.ts';

export const load: PageServerLoad = async ({ params, cookies }) => {
	const { userID } = params;

	// PERIOD DATA //
	const getStreamedPeriodData = async (period: Period) => {
		const [artists, albums, tracks] = await Promise.all([
			fetcher<Paginated<StatArtist>>(
				`${API_URL}/users/${userID}/stats/artists/top?period=${period}&limit=8`,
				'GET',
				cookies,
				null
			),
			fetcher<Paginated<StatAlbum>>(
				`${API_URL}/users/${userID}/stats/albums/top?&period=${period}&limit=8`,
				'GET',
				cookies,
				null
			),
			fetcher<Paginated<StatTrack>>(
				`${API_URL}/users/${userID}/stats/tracks/top?period=${period}&limit=8`,
				'GET',
				cookies,
				null
			)
		]);
		return { artists, albums, tracks };
	};

	const overall = getStreamedPeriodData(Period.overall).catch(() => null);
	const year = getStreamedPeriodData(Period.year).catch(() => null);
	const month = getStreamedPeriodData(Period.month).catch(() => null);
	const week = await getStreamedPeriodData(Period.week);

	const [totalScrobblesStats, history, timeline, avgDailyScrobbles, totalDistinctTracksCount] =
		await Promise.all([
			fetcher<TotalScrobbleDurationAndCount>(
				`${API_URL}/users/${userID}/stats/scrobbles/total`,
				'GET',
				cookies,
				null
			),
			fetcher<Paginated<StatScrobble>>(
				`${API_URL}/users/${userID}/scrobbles/history?period=overall&page=1`,
				'GET',
				cookies,
				null
			),
			fetcher<TimelineResult[]>(
				`${API_URL}/users/${userID}/stats/scrobbles/timeline?period=year&interval=day`,
				'GET',
				cookies,
				null
			),
			fetcher<AvgDailyScrobbles>(
				`${API_URL}/users/${userID}/stats/scrobbles/daily-avg?period=year`,
				'GET',
				cookies,
				null
			),
			fetcher<TotalDistinctCount>(
				`${API_URL}/users/${userID}/stats/tracks/total`,
				'GET',
				cookies,
				null
			)
		]);

	const yearlyScrobbleCount = timeline.reduce(
		(n, { listenedCount }) => n + (listenedCount || 0),
		0
	);

	return {
		overall: overall,
		year: year,
		month: month,
		week,
		history,
		timeline,
		yearlyScrobbleCount,
		totalScrobblesStats,
		avgDailyScrobbles,
		totalDistinctTracksCount
	};
};
