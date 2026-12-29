export type StatArtist = {
	id: string;
	name: string;
	music_brainz_id: string | null;
	scrobble_count: number | null;
	picturePath: string | null;
};

export type StatAlbum = {
	id: string;
	music_brainz_id: string | null;
	title: string;
	scrobble_count: number | null;
	artists: StatArtist[] | null;
	picturePath: string | null;
};

export type StatScrobble = {
	id: string;
	scrobbled_at: Date;
	track: StatTrack;
};

export type StatTrack = {
	id: string;
	title: string;
	music_brainz_id: string | null;
	artists: StatArtist[] | null;
	album: StatAlbum;
	scrobble_count: number;
	picturePath: string | null;
};

export type TimelineResult = {
	listenedCount: number;
	periodInterval: string;
};

export type TotalScrobbleDurationAndCount = {
	totalScrobbles: number;
	totalDuration: number;
};

export type AvgDailyScrobbles = {
	avgCount: number;
};

export type TotalDistinctCount = {
	totalCount: number;
};
