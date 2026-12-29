export type ContentType = 'artists' | 'albums' | 'tracks';
export enum AlbumType {
	Album = 'ALBUM',
	EP = 'EP',
	Single = 'SINGLE',
	Compilation = 'COMPILATION',
	Unknown = 'UNKNOWN'
}

export type Album = {
	id: number;
	title: string;
	type: AlbumType;
	artists: Artist[];
	picture: Image | null;
	musicBrainzID: string | null;
	createdAt: Date;
	updatedAt: Date;
};

export type Artist = {
	id: number;
	name: string;
	musicBrainzID: string | null;
	picture: Image | null;
	createdAt: Date;
	updatedAt: Date;
};

export type Image = {
	id: number;
	path: string;
};

export type SearchResult = {
	contentType: ContentType;
	contentID: string;
	title: string;
	path: string;
};
