import { fetcher } from '#lib/fetcher.js';
import { API_URL } from '$app/env/private';
import type { RequestHandler } from './$types';
import type { Image } from '#lib/types/content.ts';

export const POST: RequestHandler = async ({ request, cookies }) => {
	const formData = await request.formData();
	const image = formData.get('image') as File;

	const uploadFormData = new FormData();
	uploadFormData.append('image', image);

	const uploadRes = await fetcher<Image>(`${API_URL}/images`, 'POST', cookies, uploadFormData);

	return Response.json({ success: true, id: uploadRes.id, path: uploadRes.path });
};
