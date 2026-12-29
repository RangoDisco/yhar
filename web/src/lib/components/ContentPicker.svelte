<script lang="ts">
	import type { SearchResult } from '#lib/types/content.ts';
	import type { ContentType } from '#lib/types/content.ts';
	import { createContentSearch } from '#lib/components/contentSearch/content-search.svelte.ts';
	import * as Command from '#lib/components/ui/command/index.ts';
	import { Spinner } from '#lib/components/ui/spinner/index.ts';
	import ContentPicture from '#lib/components/ContentPicture.svelte';

	type Props = {
		open?: boolean;
		selected?: number[];
		onSelect: (result: SearchResult) => void;
		contentType?: ContentType;
	};

	let {
		open = $bindable(false),
		selected = $bindable([]),
		onSelect,
		contentType = $bindable('artists')
	}: Props = $props();

	const search = createContentSearch({ contentType });
	let query = $state('');

	function select(result: SearchResult) {
		onSelect(result);
		open = false;
	}

	$effect(() => {
		if (!open) {
			query = '';
			search.reset();
		}
	});
</script>

<Command.Dialog bind:open shouldFilter={false} class="top-1/4 sm:max-w-md">
	<Command.Input
		placeholder="Search artists..."
		bind:value={query}
		oninput={(e) => search.handle(e.currentTarget.value)}
	/>
	<Command.List class="max-h-100">
		{#if search.isLoading}
			<div class="flex items-center justify-center p-4">
				<Spinner />
			</div>
		{:else if search.results && search.results.length > 0}
			<Command.Group heading="Artists">
				{#each search.results as result (result.contentID)}
					<Command.Item
						value={result.contentID}
						disabled={selected.includes(Number(result.contentID))}
						onSelect={() => select(result)}
					>
						<ContentPicture
							class="h-8 w-8 shrink-0"
							src={result.path ? `/images/${result.path}` : null}
							alt={result.title}
							contentType="artists"
						/>
						<span class="line-clamp-1">{result.title}</span>
					</Command.Item>
				{/each}
			</Command.Group>
		{:else if search.hasError}
			<Command.Empty color="red">Search failed.</Command.Empty>
		{:else if query.trim() !== ''}
			<Command.Empty>No artists found.</Command.Empty>
		{/if}
	</Command.List>
</Command.Dialog>
