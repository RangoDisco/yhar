<script lang="ts">
	import ContentCardWrapper from '#lib/components/top/contentCard/ContentCardWrapper.svelte';
	import { cn } from '#lib/utils.ts';
	import ContentPicture from '#lib/components/ContentPicture.svelte';
	import type { ContentType } from '#lib/types/content.ts';

	type Props = {
		title: string;
		contentID: string | null;
		pictureUrl: string | null;
		contentType: ContentType;
		class?: string | null;
	};

	let {
		title,
		contentID = $bindable(null),
		pictureUrl,
		contentType,
		class: className
	}: Props = $props();
</script>

<article
	class={cn('min-h-content flex min-w-24 flex-col items-center justify-center gap-2', className)}
>
	<ContentCardWrapper {contentID} {contentType}>
		<ContentPicture
			class="w-full object-cover"
			url={pictureUrl}
			{contentType}
			alt={`${title}'s cover`}
		/>
		<p class="mb-auto line-clamp-2 h-14 text-center md:text-lg">{title}</p>
	</ContentCardWrapper>
</article>
