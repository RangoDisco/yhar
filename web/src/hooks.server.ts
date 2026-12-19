import { error } from '@sveltejs/kit';
import type { Handle } from '@sveltejs/kit/hooks';
import { jwtDecode } from 'jwt-decode';
import type { TokenUser } from '#lib/types/auth.ts';

export const handle = (async ({ event, resolve }) => {
	let user: TokenUser;
	const token = event.cookies?.get('access_token');

	if (token !== undefined) {
		user = jwtDecode(token);
		if (!user || !user.exp) {
			throw error(401, 'Invalid user');
		}

		event.locals.user = user;
	}

	return resolve(event);
}) satisfies Handle;
