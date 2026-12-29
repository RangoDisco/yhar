import type { ContentType, SearchResult } from '#lib/types/content.ts';
import type { Paginated } from '#lib/types/pagination.ts';
import { debounce } from '#lib/utils.ts';
import { SvelteURLSearchParams } from 'svelte/reactivity';

type ContentSearchOptions = {
	contentType?: ContentType;
};

export function createContentSearch(options: ContentSearchOptions = {}) {
	let query = $state('');
	let activeType = $state<ContentType | ''>(options.contentType ?? '');
	let results = $state<SearchResult[] | null>(null);
	let isLoading = $state(false);
	let isLoadingMore = $state(false);
	let hasError = $state(false);
	let hasNextPage = $state(false);
	let currentPage = $state(1);

	// TODO: handle race conditions and cancellation of previous requests
	const fetchPage = async (page: number) => {
		const params = new SvelteURLSearchParams({ value: query, page: page.toString() });
		if (activeType) {
			params.set('type', activeType);
		}

		const res = await fetch(`/_api/contents/search?${params.toString()}`);
		if (!res.ok) {
			hasError = true;
			return;
		}

		const json: Paginated<SearchResult> = await res.json();
		if (!results) {
			results = json.results;
		} else {
			results = [...results, ...json.results];
		}
		hasNextPage = json.pagination.has_next_page;
		currentPage = page;
	};

	const handle = debounce(async (value: string, type: ContentType | '' = activeType) => {
		activeType = type;
		query = value;
		isLoading = true;
		results = null;
		hasError = false;
		currentPage = 1;

		if (value.trim() === '') {
			isLoading = false;
			return;
		}

		await fetchPage(1);
		isLoading = false;
	}, 300);

	async function fetchNextPage() {
		if (!hasNextPage || isLoading || isLoadingMore) {
			return;
		}
		isLoadingMore = true;
		try {
			await fetchPage(currentPage + 1);
		} catch (error) {
			console.error('Error fetching next page:', error);
		} finally {
			isLoadingMore = false;
		}
	}

	function reset() {
		activeType = options.contentType ?? '';
		query = '';
		results = null;
		hasError = false;
		currentPage = 1;
		hasNextPage = false;
	}

	return {
		get activeType() {
			return activeType;
		},
		get results() {
			return results;
		},
		get isLoading() {
			return isLoading;
		},
		get isLoadingMore() {
			return isLoadingMore;
		},
		get hasError() {
			return hasError;
		},
		get hasNextPage() {
			return hasNextPage;
		},
		handle,
		fetchNextPage,
		reset
	};
}
