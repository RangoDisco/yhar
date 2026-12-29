import type { PageServerLoad } from './$types';
import { fetcher } from '#lib/fetcher.ts';
import { API_URL } from '$app/env/private';
import { type Actions, fail, redirect } from '@sveltejs/kit';
import type { SetupResponse } from '#lib/types/parameter.ts';
import { SetupSchema } from '#lib/types/forms/auth.ts';
import * as v from 'valibot';

export const load: PageServerLoad = async ({ cookies }) => {
	const isAlreadySetupRes = await fetcher<SetupResponse>(
		`${API_URL}/parameters/setup`,
		'GET',
		cookies
	);

	if (isAlreadySetupRes?.isSetup) {
		redirect(302, '/auth/login');
	}
};

export const actions = {
	default: async ({ cookies, request }) => {
		const data = await request.formData();
		const username = data.get('username')?.toString() ?? '';
		const externalID = data.get('externalID')?.toString() ?? '';
		const isPublic = data.get('isPublic') === 'true';

		const body = v.safeParse(SetupSchema, {
			username,
			password: data.get('password'),
			externalID,
			role: data.get('role'),
			isPublic
		});

		if (!body.success) {
			return fail(400, { username, externalID, isPublic, error: body.issues[0].message });
		}

		try {
			await fetcher(`${API_URL}/auth/register-first`, 'POST', cookies, JSON.stringify(body.output));
		} catch (error) {
			console.error(error);
			return fail(500, {
				username,
				externalID,
				isPublic,
				error: 'Failed to register first user'
			});
		}

		redirect(302, '/auth/login');
	}
} satisfies Actions;
