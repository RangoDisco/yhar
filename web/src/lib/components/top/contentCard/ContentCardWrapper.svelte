<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import type { Snippet } from 'svelte';
	import type { ContentType } from '#lib/types/content.js';

	type Props = {
		contentType: ContentType;
		contentID?: string | null;
		children: Snippet;
	};

	let { contentType, contentID = $bindable(null), children }: Props = $props();
</script>

<!-- Make card clickable if contentID is provided -->
{#if contentID}
	<a
		class="flex w-full flex-col items-center justify-center gap-2"
		href={resolve(`users/${page.params.userID}/top/${contentType}/${contentID}`)}
	>
		{@render children()}
	</a>
{:else}
	{@render children()}
{/if}
