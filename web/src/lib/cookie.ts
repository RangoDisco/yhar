import { ORIGIN } from '$app/env/private';

export const secureCookies = (ORIGIN ?? '').startsWith('https://');
