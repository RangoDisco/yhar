import type { PageServerLoad } from './$types';
import { fetcher } from '#lib/fetcher.ts';
import { API_URL } from '$app/env/private';
import { type Actions, fail, redirect } from '@sveltejs/kit';
import type { SetupResponse } from '#lib/types/parameter.ts';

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
		const username = data.get('username');
		const password = data.get('password');
		const extID = data.get('ext_ID');
		const role = data.get('role');
		const isPublic = data.get('isPublic') === 'true';

		if (!username || username.toString().length < 2) {
			return fail(400, {
				field: 'username',
				username: username?.toString() ?? '',
				extID: extID?.toString() ?? '',
				error: 'Username must be at least 2 characters long'
			});
		}

		if (!password || password.toString().length < 6) {
			return fail(400, {
				field: 'password',
				username: username?.toString() ?? '',
				extID: extID?.toString() ?? '',
				error: 'Password is required'
			});
		}

		if (!extID || extID.toString().length < 2) {
			return fail(400, {
				field: 'ext_ID',
				username: username?.toString() ?? '',
				extID: extID?.toString() ?? '',
				error: 'External ID must be at least 2 characters long'
			});
		}

		if (!role || role !== 'ADMIN') {
			return fail(400, {
				field: 'role',
				username: username?.toString() ?? '',
				extID: extID?.toString() ?? '',
				error: 'Role is required'
			});
		}

		try {
			await fetcher(
				`${API_URL}/auth/register-first`,
				'POST',
				cookies,
				JSON.stringify({ username, password, externalID: extID, role, isPublic })
			);
		} catch (error) {
			return fail(500, {
				field: null,
				username: username?.toString() ?? '',
				extID: extID?.toString() ?? '',
				error: 'Failed to register first user'
			});
		}

		redirect(302, '/auth/login');
	}
} satisfies Actions;
