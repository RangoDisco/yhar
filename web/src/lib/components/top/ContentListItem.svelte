<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import type { ContentType } from '#lib/types/content.ts';
	import type { StatAlbum, StatArtist } from '#lib/types/contentStats.ts';
	import ContentPicture from '#lib/components/ContentPicture.svelte';

	type Props = {
		contentID?: string | null;
		index: number;
		title: string;
		parentType: 'artists' | 'albums' | null;
		parents: StatArtist[] | StatAlbum[] | null;
		pictureUrl: string | null;
		contentType: ContentType;
		scrobbleCount: number | null;
	};

	let {
		contentID = $bindable(null),
		index,
		title,
		parentType,
		parents,
		pictureUrl,
		contentType,
		scrobbleCount
	}: Props = $props();
</script>

<article class="flex items-center justify-between gap-4">
	<div class="flex min-w-0 items-center gap-4">
		<h3 class="w-6 text-lg">{index}</h3>
		<div class="flex min-w-0 items-center gap-4">
			<ContentPicture class="h-12 w-12" src={pictureUrl} {contentType} alt={`${title}'s picture`} />
			<div class="flex min-w-0 flex-col">
				{#if contentID}
					<a
						class="line-clamp-1 w-full min-w-0 text-lg hover:underline"
						href={resolve(`users/${page.params.userID}/top/${contentType}/${contentID}`)}>{title}</a
					>
				{:else}
					<p class="line-clamp-1 w-full min-w-0 overflow-hidden text-lg text-ellipsis">{title}</p>
				{/if}
				<div class="overflow-hidden text-ellipsis whitespace-nowrap text-muted-foreground">
					{#each parents as parent, i (i)}
						{#if i < 2}
							{#if i !== 0}<span class="mx-1">·</span>{/if}<a
								class="hover:underline"
								href={parentType
									? resolve(`users/${page.params.userID}/top/${parentType}/${parent.id}`)
									: null}>{'name' in parent ? parent.name : parent.title}</a
							>
						{/if}
					{/each}
				</div>
			</div>
		</div>
	</div>
	<p class="text-muted-foreground">{scrobbleCount}</p>
</article>
