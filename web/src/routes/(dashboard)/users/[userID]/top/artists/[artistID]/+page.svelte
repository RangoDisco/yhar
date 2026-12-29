<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import ContentListWrapper from '#lib/components/top/ContentListWrapper.svelte';
	import ContentListItem from '#lib/components/top/ContentListItem.svelte';
	import ContentCard from '#lib/components/top/contentCard/ContentCard.svelte';
	import HistoryList from '#lib/components/top/tracks/HistoryList.svelte';
	import SvelteHead from '#lib/components/SvelteHead.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import MusicBrainzLogo from '#lib/components/logo/MusicBrainzLogo.svelte';
	import Heatmap from '#lib/components/heatmap/Heatmap.svelte';
	import ContentPicture from '#lib/components/ContentPicture.svelte';
	import Pen from '@lucide/svelte/icons/pen';

	let { data } = $props();
</script>

<SvelteHead title={data.artist.name} description="Listening stats for {data.artist.name}" />
<div class="flex flex-col gap-8">
	<section class="flex w-full items-start gap-8">
		<ContentPicture
			class="h-24 w-24 max-w-fit shrink-0 md:h-56 md:w-56"
			src={`/images/${data.artist.picturePath}`}
			alt="{data.artist.name}'s picture"
			contentType="artists"
		/>
		<div class="flex w-full flex-col">
			<div class="flex items-center gap-4">
				<p class="text-3xl lg:text-4xl">
					{data.artist.name}
				</p>
				{#if data.user?.role === 'ADMIN'}
					<Button size="icon" variant="ghost" href="/artists/{data.artist.id}/edit">
						<span class="sr-only">Edit</span>
						<Pen />
					</Button>
				{/if}
			</div>
			<p class="text-muted-foreground">{data.artist.scrobble_count} total listens</p>
			{#if data.artist.music_brainz_id != null}
				<Button
					variant="ghost"
					size="icon-lg"
					href="https://musicbrainz.org/artist/{data.artist.music_brainz_id}"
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
		<!--TOP ALBUMS-->
		<ContentListWrapper
			title="Albums"
			url={resolve(`users/${page.params.userID}/top/albums?artists=${data.artist.id}`)}
		>
			<div
				class="grid grid-cols-3 gap-4 overflow-auto md:auto-cols-[minmax(160px,1fr)] md:grid-flow-col md:grid-cols-[repeat(auto-fill,minmax(160px,1fr))]"
			>
				{#each data.albums.results as album, i (album.id)}
					<div class={i >= 6 ? 'hidden lg:block' : ''}>
						<ContentCard
							title={album.title}
							pictureUrl={`/images/${album.picturePath}`}
							contentType="albums"
							contentID={album.id}
						/>
					</div>
				{/each}
			</div>
		</ContentListWrapper>
		<div class="flex flex-col gap-8 lg:flex-row lg:gap-36">
			<!--TOP TRACKS-->
			<ContentListWrapper
				title="Tracks"
				url={resolve(`users/${page.params.userID}/top/tracks?artists=${data.artist.id}`)}
			>
				<div class="flex w-full flex-col gap-4">
					{#each data.tracks.results as track, i (track.id)}
						<ContentListItem
							index={i + 1}
							title={track.title}
							pictureUrl={`/images/${track.picturePath}`}
							scrobbleCount={track.scrobble_count}
							parentType="albums"
							parents={[track.album]}
							contentType="tracks"
							contentID={track.id}
						/>
					{/each}
				</div>
			</ContentListWrapper>

			<!--HISTORY-->
			<HistoryList
				scrobbles={data.history.results}
				url={resolve(`users/${page.params.userID}/history?artists=${data.artist.id}`)}
				parentType="albums"
			/>
		</div>
	</div>
</div>
