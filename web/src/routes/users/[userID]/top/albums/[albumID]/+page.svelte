<script lang="ts">
    import ContentListWrapper from "#lib/components/top/ContentListWrapper.svelte";
    import ContentListItem from "#lib/components/top/ContentListItem.svelte";
    import {page} from "$app/state";
    import UploadableImage from "#lib/components/top/UploadableImage.svelte";
    import SvelteHead from "#lib/components/SvelteHead.svelte";
    import MusicBrainzLogo from "#lib/components/logo/MusicBrainzLogo.svelte";
    import {Button} from "#lib/components/ui/button/index.js";
    import Heatmap from "#lib/components/heatmap/Heatmap.svelte";

    let {data} = $props();
</script>

<SvelteHead title={data.album.title} description="Top tracks for {data.album.title}"/>
<div class="flex flex-col gap-8">
    <section class="flex items-center gap-4">
        <UploadableImage
                pictureUrl={`${data.album.pictureDomain}/images/${data.album.picturePath}`}
                alt="{data.album.title}'s picture"
                contentType="albums"
                contentID={parseInt(data.album.id)}
                uploadEnabled={data.user?.role === 'ADMIN'}
        />
        <div class="flex flex-col">
            <p class="text-3xl lg:text-4xl">{data.album.title}</p>
            <div class="flex items-center gap-1">
                {#each data.album.artists as artist, i}
                    {#if i < 3}
                        {#if i !== 0}
                            ·
                        {/if}
                        <a
                                class="text-sm text-muted-foreground hover:underline"
                                href="/users/{page.params.userID}/top/artists/{artist.id}">{artist.name}</a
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
        <!--TOP TRACKS-->
        <ContentListWrapper title="Top tracks">
            <div class="flex flex-col gap-4">
                {#each data.tracks.results as track, i (track.id)}
                    <ContentListItem
                            index={i + 1}
                            title={track.title}
                            pictureUrl={`${track.pictureDomain}/images/${track.picturePath}`}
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
