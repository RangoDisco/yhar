import { type Actions, fail, redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { API_URL } from '$app/env/private';
import { fetcher } from '#lib/fetcher.ts';
import { secureCookies } from '#lib/cookie.ts';
import type { LoginResponse } from '#lib/types/auth.ts';
import * as v from 'valibot';
import { LoginSchema } from '#lib/types/forms/auth.ts';

export const load: PageServerLoad = async ({ cookies }) => {
	const token = cookies?.get('access_token');

	if (token) {
		redirect(302, '/');
	}
};

export const actions = {
	default: async ({ cookies, request }) => {
		const data = await request.formData();
		const username = data.get('username')?.toString() ?? '';
		const password = data.get('password')?.toString() ?? '';

		const body = v.safeParse(LoginSchema, { username, password });

		if (!body.success) {
			return fail(400, {
				username: username,
				error: body.issues[0]?.message ?? 'Invalid input'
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
				username: username,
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
