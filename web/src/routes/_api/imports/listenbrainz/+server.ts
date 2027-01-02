import { fetcher } from '#lib/fetcher.ts';
import { API_URL } from '$app/env/private';
import type { RequestHandler } from './$types';
import { ListenBrainzImportSchema } from '#lib/types/forms/content.ts';
import * as v from 'valibot';

export const POST: RequestHandler = async ({ request, cookies }) => {
	const formData = await request.formData();

	const body = v.safeParse(ListenBrainzImportSchema, { file: formData.get('file') });
	if (!body.success) {
		return new Response(JSON.stringify({ error: body.issues[0] }), { status: 400 });
	}

	const importFormData = new FormData();
	importFormData.append('file', body.output.file);

	const res = await fetcher<{ success: boolean }>(
		`${API_URL}/imports/listenbrainz`,
		'POST',
		cookies,
		importFormData
	);

	return Response.json({ ...res });
};
