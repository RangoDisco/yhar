<script lang="ts">
    import ContentListWrapper from "#lib/components/top/ContentListWrapper.svelte";
    import ContentListItem from "#lib/components/top/ContentListItem.svelte";
    import ContentCard from "#lib/components/top/contentCard/ContentCard.svelte";
    import UploadableImage from "#lib/components/top/UploadableImage.svelte";
    import HistoryList from "#lib/components/top/tracks/HistoryList.svelte";
    import SvelteHead from "#lib/components/SvelteHead.svelte";
    import {Button} from "#lib/components/ui/button/index.js";
    import MusicBrainzLogo from "#lib/components/logo/MusicBrainzLogo.svelte";
    import Heatmap from "#lib/components/heatmap/Heatmap.svelte";

    let {data} = $props();
</script>

<SvelteHead title={data.artist.name} description="Listening stats for {data.artist.name}"/>
<div class="flex flex-col gap-8">
    <section class="flex w-full items-start gap-8">
        <UploadableImage
                pictureUrl={`${data.artist.pictureDomain}/images/${data.artist.picturePath}`}
                alt="{data.artist.name}'s picture"
                contentType="artists"
                contentID={parseInt(data.artist.id)}
                uploadEnabled={data.user?.role === 'ADMIN'}
        />
        <div class="flex w-full flex-col">
            <p class="text-3xl lg:text-4xl">{data.artist.name}</p>
            <p class="text-muted-foreground">{data.artist.scrobble_count} total listens</p>
            {#if data.artist.music_brainz_id != null}
                <Button
                        variant="ghost"
                        size="icon-lg"
                        href="https://musicbrainz.org/artist/{data.artist.music_brainz_id}"
                        target="_blank"
                >
                    <MusicBrainzLogo/>
                </Button>
            {/if}
            <div class="hidden overflow-scroll w-full xl:flex">
                <Heatmap data={data.timeline}/>
            </div>
        </div>
    </section>

    <div class="flex flex-col overflow-scroll w-full xl:hidden">
		                <span class="font-medium text-muted-foreground mb-2">{data.yearlyScrobbleCount}
                            listens in the last year</span>
        <Heatmap data={data.timeline}/>
    </div>

    <div class="flex flex-col gap-8">
        <!--TOP ALBUMS-->
        <ContentListWrapper title="Albums" url="top/albums?artists={data.artist.id}">
            <div class="grid gap-4 grid-cols-3 md:grid-flow-col md:grid-cols-[repeat(auto-fill,minmax(160px,1fr))] md:auto-cols-[minmax(160px,1fr)] overflow-auto">
                {#each data.albums.results as album, i (album.id)}
                    <div class={i >= 6 ? 'hidden lg:block' : ''}>
                        <ContentCard
                                title={album.title ?? album.name}
                                pictureUrl={`${album.pictureDomain}/images/${album.picturePath}`}
                                contentType="albums"
                                contentID={album.id}
                        />
                    </div>
                {/each}
            </div>
        </ContentListWrapper>
        <div class="flex flex-col gap-8 lg:flex-row lg:gap-36">
            <!--TOP TRACKS-->
            <ContentListWrapper title="Tracks" url="top/tracks?artists={data.artist.id}">
                <div class="flex w-full flex-col gap-4">
                    {#each data.tracks.results as track, i (track.id)}
                        <ContentListItem
                                index={i + 1}
                                title={track.title}
                                pictureUrl={`${track.pictureDomain}/images/${track.picturePath}`}
                                scrobbleCount={track.scrobble_count}
                                parentType="albums"
                                parents={[track.album]}
                                contentType="tracks"
                        />
                    {/each}
                </div>
            </ContentListWrapper>

            <!--HISTORY-->
            <HistoryList
                    scrobbles={data.history.results}
                    url="history?artists={data.artist.id}"
                    parentType="albums"
            />
        </div>
    </div>
</div>
