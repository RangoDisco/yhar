import * as v from 'valibot';

export const LoginSchema = v.object({
	username: v.pipe(
		v.string(),
		v.minLength(1, 'Username must be at least 1 character long'),
		v.maxLength(75, 'Username must be at most 75 characters long')
	),
	password: v.pipe(
		v.string(),
		v.minLength(1, 'Password must be at least 1 character long'),
		v.maxLength(75, 'Password must be at most 75 characters long')
	)
});

export const SetupSchema = v.object({
	username: v.pipe(
		v.string(),
		v.minLength(2, 'Username must be at least 2 characters long'),
		v.maxLength(75, 'Username must be at most 75 characters long')
	),
	password: v.pipe(v.string(), v.minLength(6, 'Password must be at least 6 characters long')),
	externalID: v.pipe(v.string(), v.minLength(2, 'External ID must be at least 2 characters long')),
	role: v.literal('ADMIN', 'The first user must be an admin'),
	isPublic: v.boolean()
});
