<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import * as Tabs from '#lib/components/ui/tabs/index.ts';
	import ContentListItem from '#lib/components/top/ContentListItem.svelte';
	import ContentListWrapper from '#lib/components/top/ContentListWrapper.svelte';
	import ContentCard from '#lib/components/top/contentCard/ContentCard.svelte';
	import { Period } from '#lib/types/period.ts';
	import HistoryList from '#lib/components/top/tracks/HistoryList.svelte';
	import SvelteHead from '#lib/components/SvelteHead.svelte';
	import Heatmap from '#lib/components/heatmap/Heatmap.svelte';
	import StatCard from '#lib/components/top/StatCard.svelte';
	import dayjs from 'dayjs';
	import duration from 'dayjs/plugin/duration.js';

	dayjs.extend(duration);

	const { data } = $props();
	const periods = [Period.week, Period.month, Period.year, Period.overall];
</script>

<SvelteHead title="Top" />
<div class="relative grid grid-cols-4 gap-12">
	<div class="col-span-4 flex flex-col gap-8 2xl:col-span-3">
		<h1 class="text-2xl text-muted-foreground">Recap</h1>
		<!--All time recap-->
		<div class="flex flex-col gap-8 lg:flex-row lg:justify-between">
			<div class="grid grid-cols-2 gap-6 lg:w-1/3">
				<StatCard
					title="Total listens"
					description={data.totalScrobblesStats.totalScrobbles.toString()}
				/>
				<StatCard
					title="Total time"
					description={dayjs.duration(data.totalScrobblesStats.totalDuration).asDays().toFixed(0) +
						' days'}
				/>
				<StatCard
					title="Avg listens per day"
					description={data.avgDailyScrobbles.avgCount.toFixed(2)}
				/>
				<StatCard
					title="Tracks listened"
					description={data.totalDistinctTracksCount.totalCount.toString()}
				/>
			</div>
			<div class="flex w-full flex-col overflow-scroll">
				<span class="mb-2 font-medium text-muted-foreground"
					>{data.yearlyScrobbleCount}
					listens in the last year</span
				>
				<Heatmap data={data.timeline} />
			</div>
		</div>
		<Tabs.Root value="week">
			<Tabs.List class="mx-auto w-full">
				{#each periods as period (period)}
					<Tabs.Trigger value={period}
						>{period.charAt(0).toUpperCase() + period.slice(1)}</Tabs.Trigger
					>
				{/each}
			</Tabs.List>
			{#each periods as period (period)}
				<Tabs.Content value={period} class="flex flex-col gap-8">
					{#await data[period]}
						Loading...
					{:then periodData}
						<!--TOP ARTISTS-->
						<ContentListWrapper
							title="Artists"
							url={resolve(`users/${page.params.userID}/top/artists`)}
						>
							<div
								class="grid grid-cols-3 gap-4 overflow-auto md:auto-cols-[minmax(160px,1fr)] md:grid-flow-col md:grid-cols-[repeat(auto-fill,minmax(160px,1fr))]"
							>
								{#each periodData?.artists.results as artist, i (artist.id)}
									<div class={i >= 6 ? 'hidden lg:block' : ''}>
										<ContentCard
											title={artist.name}
											pictureUrl={`/images/${artist.picturePath}`}
											contentType="artists"
											contentID={artist.id}
										/>
									</div>
								{/each}
							</div>
						</ContentListWrapper>

						<!--TOP ALBUMS-->
						<ContentListWrapper
							title="Albums"
							url={resolve(`users/${page.params.userID}/top/albums`)}
						>
							<div
								class="grid grid-cols-3 gap-4 overflow-auto md:auto-cols-[minmax(160px,1fr)] md:grid-flow-col md:grid-cols-[repeat(auto-fill,minmax(160px,1fr))]"
							>
								{#each periodData?.albums.results as album, i (album.id)}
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

						<!--TOP TRACKS-->
						<ContentListWrapper
							title="Tracks"
							url={resolve(`users/${page.params.userID}/top/tracks`)}
						>
							<div class="flex flex-col gap-4">
								{#each periodData?.tracks.results as track, i (track.id)}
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
					{/await}
				</Tabs.Content>
			{/each}
		</Tabs.Root>
	</div>

	<!--HISTORY-->
	<div class="md:-block sticky top-5 col-span-4 h-fit 2xl:col-span-1">
		<HistoryList
			scrobbles={data.history.results}
			url={resolve(`users/${page.params.userID}/history`)}
			parentType="artists"
			shouldShowDeleteButton={false}
		/>
	</div>
</div>
