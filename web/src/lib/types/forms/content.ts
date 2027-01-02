import * as v from 'valibot';
import { AlbumType } from '#lib/types/content.ts';

export type ArtistMetadata = {
	id: number;
	name: string;
	image: {
		path: string;
	} | null;
};

export const UpdateAlbumSchema = v.object({
	title: v.pipe(
		v.string(),
		v.minLength(2, 'Title must be at least 2 characters long'),
		v.maxLength(150, 'Title must be at most 150 characters long')
	),
	imageID: v.optional(v.pipe(v.number(), v.minValue(1, 'Image ID must be a positive integer'))),
	musicbrainzID: v.optional(v.pipe(v.string(), v.uuid('MusicBrainz ID must be a valid UUID'))),
	artistIDs: v.optional(
		v.pipe(
			v.array(v.pipe(v.number(), v.minValue(1, 'Artist ID must be a positive integer'))),
			v.minLength(1, 'Album should have at least one artist ID')
		)
	),
	type: v.pipe(v.string(), v.enum(AlbumType))
});

export const UpdateArtistSchema = v.object({
	name: v.pipe(
		v.string(),
		v.minLength(2, 'Name must be at least 2 characters long'),
		v.maxLength(150, 'Name must be at most 150 characters long')
	),
	imageID: v.optional(v.pipe(v.number(), v.minValue(1, 'Image ID must be a positive integer'))),
	musicbrainzID: v.optional(v.pipe(v.string(), v.uuid('MusicBrainz ID must be a valid UUID')))
});

export const ListenBrainzImportSchema = v.object({
	file: v.pipe(
		v.file('File is required'),
		v.mimeType(['application/zip', 'application/x-zip-compressed'], 'File must be a ZIP file'),
		v.maxSize(50 * 1024 * 1024, 'File size must be less than 50MB')
	)
});
