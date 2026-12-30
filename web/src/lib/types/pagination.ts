export type Paginated<T> = {
	results: T[];
	pagination: {
		totalCount: number;
		hasNextPage: boolean;
	};
};
