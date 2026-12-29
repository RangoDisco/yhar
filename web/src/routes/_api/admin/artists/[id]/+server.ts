import type { RequestHandler } from './$types';
import { fetcher } from '#lib/fetcher.ts';
import type { Artist } from '#lib/types/content.ts';
import { API_URL } from '$app/env/private';
import { UpdateArtistSchema } from '#lib/types/forms/content.ts';
import * as v from 'valibot';

export const PATCH: RequestHandler = async ({ params, request, cookies }) => {
	try {
		const { id } = params;

		const body = v.safeParse(UpdateArtistSchema, await request.json());
		if (!body.success) {
			return new Response(JSON.stringify({ error: body.issues[0] }), { status: 400 });
		}

		const res = await fetcher<Artist>(
			`${API_URL}/artists/${id}`,
			'PATCH',
			cookies,
			JSON.stringify(body.output)
		);

		return new Response(JSON.stringify({ artist: res }), { status: 200 });
	} catch (error) {
		console.error(error);
		return new Response(JSON.stringify({ error: 'Failed to update artist' }), { status: 500 });
	}
};
