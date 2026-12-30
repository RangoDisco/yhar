export type StatArtist = {
	id: string;
	name: string;
	musicBrainzID: string | null;
	scrobbleCount: number | null;
	imagePath: string | null;
};

export type StatAlbum = {
	id: string;
	musicBrainzID: string | null;
	title: string;
	scrobbleCount: number | null;
	artists: StatArtist[] | null;
	imagePath: string | null;
};

export type StatScrobble = {
	id: string;
	scrobbledAt: Date;
	track: StatTrack;
};

export type StatTrack = {
	id: string;
	title: string;
	musicBrainzID: string | null;
	artists: StatArtist[] | null;
	album: StatAlbum;
	scrobbleCount: number;
	imagePath: string | null;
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
