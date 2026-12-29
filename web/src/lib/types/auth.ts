export type LoginResponse = {
	access_token: string;
	refresh_token: string;
};

export type UserResponse = {
	id: number;
	username: string;
};

export type TokenUser = {
	id: string;
	username: string;
	role: 'USER' | 'ADMIN';
	expiresAt: number;
	exp: number;
};
