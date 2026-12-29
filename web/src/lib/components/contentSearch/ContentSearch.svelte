<script lang="ts">
	import * as Command from '#lib/components/ui/command/index.ts';
	import * as Kbd from '#lib/components/ui/kbd/index.js';
	import * as Sidebar from '#lib/components/ui/sidebar/index.ts';
	import * as Tabs from '#lib/components/ui/tabs/index.ts';
	import { Spinner } from '#lib/components/ui/spinner/index.ts';

	import Search from '@lucide/svelte/icons/search';
	import ContentPicture from '#lib/components/ContentPicture.svelte';
	import { useSidebar } from '#lib/components/ui/sidebar/index.ts';
	import { createContentSearch } from '#lib/components/contentSearch/content-search.svelte.ts';

	type Props = {
		userID: number;
	};

	let { userID }: Props = $props();

	const contentSearch = createContentSearch({});
	let open = $state(false);
	let searchQuery = $state('');
	let bottomListRef: HTMLDivElement | null = $state(null);
	let { setOpenMobile } = useSidebar();

	const handleKeyDown = (event: KeyboardEvent) => {
		if (event.key === 'k' && (event.metaKey || event.ctrlKey)) {
			event.preventDefault();
			open = true;
		}
	};

	const handleNav = () => {
		setOpenMobile(false);
		open = false;
	};

	// EFFECTS
	$effect(() => {
		if (!open) {
			searchQuery = '';
			contentSearch.reset();
			bottomListRef = null;
		}
	});

	$effect(() => {
		if (!bottomListRef || !contentSearch.hasNextPage || contentSearch.isLoading) {
			return;
		}

		const observer = new IntersectionObserver(async (entries) => {
			if (entries[0].isIntersecting) {
				await contentSearch.fetchNextPage();
			}
		});

		observer.observe(bottomListRef);

		return () => {
			observer.disconnect();
		};
	});
</script>

<svelte:document onkeydown={handleKeyDown} />

<div class="flex flex-col gap-4">
	<Sidebar.MenuButton onclick={() => (open = true)}>
		{#snippet tooltipContent()}
			<div>
				Search
				<Kbd.Root>⌘K</Kbd.Root>
			</div>
		{/snippet}
		<Search />
		<span>Search</span>
	</Sidebar.MenuButton>

	<Command.Dialog bind:open shouldFilter={false} class="top-1/4 sm:max-w-md">
		<Command.Input
			placeholder="Search..."
			bind:value={searchQuery}
			oninput={(e) => contentSearch.handle(e.currentTarget.value)}
		/>
		<Command.List class="max-h-100">
			{#if (contentSearch.results && contentSearch.results.length > 0) || contentSearch.isLoading}
				<Tabs.Root
					value={contentSearch.activeType}
					class="mt-3 w-full px-2"
					activationMode="manual"
					onValueChange={(value) => contentSearch.handle(searchQuery, value)}
				>
					<Tabs.List>
						<Tabs.Trigger value="">All</Tabs.Trigger>
						<Tabs.Trigger value="artists">Artists</Tabs.Trigger>
						<Tabs.Trigger value="albums">Albums</Tabs.Trigger>
						<Tabs.Trigger value="tracks">Tracks</Tabs.Trigger>
					</Tabs.List>
				</Tabs.Root>
			{/if}

			{#if contentSearch.isLoading}
				<div class="flex items-center justify-center p-4">
					<Spinner />
				</div>
			{/if}

			{#if !contentSearch.isLoading && contentSearch.results && contentSearch.results.length > 0}
				<Command.Group heading="Results">
					{#each contentSearch.results as result (`${result.contentType}-${result.contentID}`)}
						<Command.LinkItem
							href={`/users/${userID}/top/${result.contentType}/${result.contentID}`}
							class="max-h-14 cursor-pointer"
							value={result.contentID}
							onclick={handleNav}
						>
							<ContentPicture
								class="h-8 min-w-8"
								src={`/images/${result.path}`}
								contentType={result.contentType}
								alt={result.title}
							/>
							<div class="gap-1/2 flex flex-col">
								<span class="line-clamp-1 text-base">{result.title}</span>
								<span class="text-sm font-medium text-muted-foreground"
									>{result.contentType.charAt(0).toUpperCase() + result.contentType.slice(1)}</span
								>
							</div>
						</Command.LinkItem>
					{/each}
					<div bind:this={bottomListRef}></div>

					{#if contentSearch.isLoadingMore}
						<div class="flex items-center justify-center p-4">
							<Spinner />
						</div>
					{/if}
				</Command.Group>
			{:else if contentSearch.hasError}
				<Command.Empty color="red">An error occurred.</Command.Empty>
			{:else if contentSearch.results && contentSearch.results.length === 0}
				<Command.Empty>No results found.</Command.Empty>
			{/if}
		</Command.List>
	</Command.Dialog>
</div>
