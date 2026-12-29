<script lang="ts">
	import ContentPicture from '#lib/components/ContentPicture.svelte';
	import ContentListWrapper from '#lib/components/top/ContentListWrapper.svelte';
	import ContentListItem from '#lib/components/top/ContentListItem.svelte';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import SvelteHead from '#lib/components/SvelteHead.svelte';
	import MusicBrainzLogo from '#lib/components/logo/MusicBrainzLogo.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import Heatmap from '#lib/components/heatmap/Heatmap.svelte';
	import Pen from '@lucide/svelte/icons/pen';

	let { data } = $props();
</script>

<SvelteHead title={data.album.title} description="Top tracks for {data.album.title}" />
<div class="flex flex-col gap-8">
	<section class="flex items-center gap-4">
		<ContentPicture
			class="h-24 w-24 max-w-fit shrink-0 md:h-56 md:w-56"
			src={`/images/${data.album.picturePath}`}
			alt="{data.album.title}'s picture"
			contentType="albums"
		/>
		<div class="flex flex-col">
			<div class="flex items-center gap-4">
				<p class="text-3xl lg:text-4xl">
					{data.album.title}
				</p>
				{#if data.user?.role === 'ADMIN'}
					<Button size="icon" variant="ghost" href="/albums/{data.album.id}/edit">
						<span class="sr-only">Edit</span>
						<Pen />
					</Button>
				{/if}
			</div>
			<div class="flex items-center gap-1">
				{#each data.album.artists as artist, i (i)}
					{#if i < 3}
						{#if i !== 0}
							·
						{/if}
						<a
							class="text-sm text-muted-foreground hover:underline"
							href={resolve('/(dashboard)/users/[userID]/top/artists/[artistID]', {
								userID: page.params.userID as string,
								artistID: artist.id
							})}>{artist.name}</a
						>
					{/if}
				{/each}
			</div>
			<p class="text-muted-foreground">{data.album.scrobble_count} scrobbles</p>
			{#if data.album.music_brainz_id != null}
				<Button
					variant="ghost"
					size="icon-lg"
					href="https://musicbrainz.org/release/{data.album.music_brainz_id}"
					target="_blank"
				>
					<MusicBrainzLogo />
				</Button>
			{/if}
			<div class="hidden w-full overflow-scroll xl:flex">
				<Heatmap data={data.timeline} />
			</div>
		</div>
	</section>

	<div class="flex w-full flex-col overflow-scroll xl:hidden">
		<span class="mb-2 font-medium text-muted-foreground"
			>{data.yearlyScrobbleCount}
			listens in the last year</span
		>
		<Heatmap data={data.timeline} />
	</div>

	<div class="flex flex-col gap-8">
		<!--TOP TRACKS-->
		<ContentListWrapper title="Top tracks">
			<div class="flex flex-col gap-4">
				{#each data.tracks.results as track, i (track.id)}
					<ContentListItem
						index={i + 1}
						title={track.title}
						pictureUrl={`/images/${track.picturePath}`}
						scrobbleCount={track.scrobble_count}
						parentType="artists"
						parents={track.artists}
						contentType="tracks"
						contentID={track.id}
					/>
				{/each}
			</div>
		</ContentListWrapper>
	</div>
</div>
