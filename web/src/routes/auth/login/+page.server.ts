import { type Actions, fail, redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { API_URL } from '$app/env/private';
import { fetcher } from '#lib/fetcher.js';
import { secureCookies } from '#lib/cookie.js';
import type { LoginResponse } from '#lib/types/auth.js';

export const load: PageServerLoad = async ({ cookies }) => {
	const token = cookies?.get('access_token');

	if (token) {
		redirect(302, '/');
	}
};

export const actions = {
	default: async ({ cookies, request }) => {
		const data = await request.formData();
		const username = data.get('username');
		const password = data.get('password');

		if (!username || username.toString().length < 2) {
			return fail(400, {
				field: 'username',
				username: username?.toString() ?? '',
				error: 'Username must be at least 2 characters long'
			});
		}

		if (!password || password.toString().length < 6) {
			return fail(400, {
				field: 'password',
				username: username?.toString() ?? '',
				error: 'Password is required'
			});
		}
		let response: LoginResponse;
		try {
			response = await fetcher<LoginResponse>(
				`${API_URL}/auth/login`,
				'POST',
				cookies,
				JSON.stringify({ username, password })
			);
		} catch {
			return fail(401, {
				field: null,
				username: username?.toString() ?? '',
				error: 'Invalid username or password'
			});
		}

		cookies.set('access_token', response.access_token, {
			path: '/',
			httpOnly: true,
			sameSite: 'strict',
			secure: secureCookies
		});

		cookies.set('refresh_token', response.refresh_token, {
			path: '/',
			httpOnly: true,
			sameSite: 'strict',
			secure: secureCookies
		});

		redirect(302, '/');
	}
} satisfies Actions;
