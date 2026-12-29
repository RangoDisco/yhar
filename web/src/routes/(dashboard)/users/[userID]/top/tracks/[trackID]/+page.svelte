<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import SvelteHead from '#lib/components/SvelteHead.svelte';
	import MusicBrainzLogo from '#lib/components/logo/MusicBrainzLogo.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import HistoryList from '#lib/components/top/tracks/HistoryList.svelte';
	import ContentPicture from '#lib/components/ContentPicture.svelte';

	let { data } = $props();
</script>

<SvelteHead title={data.track.title} description="Top tracks for {data.track.title}" />
<main class="flex flex-col gap-8">
	<section class="flex items-center gap-4">
		<ContentPicture
			class="h-24 w-24 max-w-fit shrink-0 md:h-56 md:w-56"
			src={`/images/${data.track.album.picturePath}`}
			alt="{data.track.title}'s picture"
			contentType="albums"
		/>
		<div class="flex flex-col">
			<p class="text-3xl lg:text-4xl">{data.track.title}</p>
			<div class="flex items-center gap-1">
				{#each data.track.artists as artist, i (i)}
					{#if i < 3}
						{#if i !== 0}
							·
						{/if}
						<a
							class="text-sm text-muted-foreground hover:underline"
							href={resolve('/(dashboard)/users/[userID]/top/artists/[artistID]', {
								userID: page.params.userID as string,
								artistID: artist.id
							})}
						>
							{artist.name}
						</a>
					{/if}
				{/each}
			</div>
			<p class="text-muted-foreground">{data.track.scrobble_count} scrobbles</p>
			{#if data.track.music_brainz_id != null}
				<Button
					variant="ghost"
					size="icon-lg"
					href="https://musicbrainz.org/recording/{data.track.music_brainz_id}"
					target="_blank"
				>
					<MusicBrainzLogo />
				</Button>
			{/if}
		</div>
	</section>
	<HistoryList
		scrobbles={data.history.results}
		url={resolve(`users/${page.params.userID}/history?tracks=${data.track.id}`)}
		parentType="albums"
	/>
</main>
