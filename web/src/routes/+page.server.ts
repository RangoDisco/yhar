import type { PageServerLoad } from './$types';
import { fetcher } from '#lib/fetcher.js';
import { API_URL } from '$app/env/private';
import { redirect } from '@sveltejs/kit';
import type { GetMeResponse } from '#lib/types/auth.ts';
import type { SetupResponse } from '#lib/types/parameter.ts';

export const load: PageServerLoad = async ({ cookies }) => {
	const isAlreadySetupRes = await fetcher<SetupResponse>(
		`${API_URL}/parameters/setup`,
		'GET',
		cookies
	);

	if (!isAlreadySetupRes?.isSetup) {
		redirect(302, '/setup');
	}

	if (cookies.get('access_token')) {
		// Get current user and redirect to their profile
		const response = await fetcher<GetMeResponse>(`${API_URL}/users/me`, 'GET', cookies, null);
		const userID = response.user.id;

		redirect(302, `/users/${userID}/top`);
	}

	// Otherwise, redirect to login
	redirect(302, `/auth/login`);
};
