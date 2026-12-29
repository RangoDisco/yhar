<script lang="ts">
	import * as Tooltip from '#lib/components/ui/tooltip/index.ts';
	import { Button } from '#lib/components/ui/button/index.ts';
	import { Trash } from '@lucide/svelte';
	import dayjs from 'dayjs';
	import relativeTime from 'dayjs/plugin/relativeTime';

	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import type { StatScrobble } from '#lib/types/contentStats.ts';
	import ContentPicture from '#lib/components/ContentPicture.svelte';

	dayjs.extend(relativeTime);

	type Props = {
		scrobble: StatScrobble;
		parentType: 'artists' | 'albums';
		handleDelete: (id: string) => void;
		shouldShowDeleteButton: boolean;
	};

	let { scrobble, parentType, handleDelete, shouldShowDeleteButton }: Props = $props();
</script>

<article class="flex items-center justify-between gap-4">
	<div class="flex w-full min-w-0 items-center gap-4">
		<ContentPicture
			class="w-12"
			src={`/images/${scrobble.track.picturePath}`}
			alt={`${scrobble.track.title}`}
			contentType="tracks"
		/>
		<div class="flex w-full min-w-0 justify-between gap-4">
			<div class="flex min-w-0 flex-col">
				<a
					class="line-clamp-1 w-full min-w-0 hover:underline"
					href={resolve('/(dashboard)/users/[userID]/top/tracks/[trackID]', {
						userID: page.params.userID as string,
						trackID: scrobble.track.id
					})}>{scrobble.track.title}</a
				>
				<div class="overflow-hidden text-ellipsis whitespace-nowrap text-muted-foreground">
					{#if parentType === 'artists'}
						{#each scrobble.track.artists as artist, i (i)}
							{#if i !== 0}<span class="align-center mx-1">·</span>{/if}<a
								class="text-sm hover:underline"
								href={resolve('/(dashboard)/users/[userID]/top/artists/[artistID]', {
									userID: page.params.userID as string,
									artistID: artist.id
								})}>{artist.name}</a
							>
						{/each}
					{:else}
						<a
							class="text-muted-foreground hover:underline"
							href={resolve('/(dashboard)/users/[userID]/top/albums/[albumID]', {
								userID: page.params.userID as string,
								albumID: scrobble.track.album.id
							})}>{scrobble.track.album.title}</a
						>
					{/if}
				</div>
			</div>

			<Tooltip.Root>
				<Tooltip.Trigger>
					<p class="text-sm whitespace-nowrap text-muted-foreground">
						{dayjs(scrobble.scrobbled_at).fromNow()}
					</p>
				</Tooltip.Trigger>
				<Tooltip.Content>
					<p class="text-sm">{dayjs(scrobble.scrobbled_at).format('YYYY-MM-DD HH:mm ')}</p>
				</Tooltip.Content>
			</Tooltip.Root>
		</div>
	</div>
	{#if shouldShowDeleteButton}
		<Button
			variant="outline"
			size="icon"
			onclick={() => handleDelete(scrobble.id)}
			aria-label="Delete scrobble"
		>
			<Trash />
		</Button>
	{/if}
</article>
