export type LoginResponse = {
	access_token: string;
	refresh_token: string;
};

export type GetMeResponse = {
	user: {
		id: string;
	};
};

export type TokenUser = {
	id: string;
	username: string;
	role: 'USER' | 'ADMIN';
	expiresAt: number;
	exp: number;
};
