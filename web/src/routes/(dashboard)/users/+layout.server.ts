import type { LayoutServerLoad } from './$types';
import { API_URL } from '$app/env/private';
import { fetcher } from '#lib/fetcher.ts';
import type { UserResponse } from '#lib/types/auth.ts';

export const load: LayoutServerLoad = async ({ params, cookies }) => ({
	targetUser: await fetcher<UserResponse>(`${API_URL}/users/${params.userID}`, 'GET', cookies)
});
