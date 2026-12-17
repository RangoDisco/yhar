<script lang="ts">
	import type { Snippet } from 'svelte';

	import type { ResolvedPathname } from '$app/types';
	import { cn } from '#lib/utils.ts';

	type Props = {
		title: string;
		url?: ResolvedPathname | null;
		children: Snippet;
		class?: string | null;
	};

	let { title, url = $bindable(null), children, class: className }: Props = $props();
</script>

<section class={cn('flex w-full flex-col gap-3', className)}>
	<div class="flex items-center justify-between">
		<h1 class="text-sm text-foreground/70 md:text-base">
			{#if url}
				<a class="font-medium text-foreground/70 hover:underline" href={url}>
					{title}
				</a>
			{:else}
				{title}
			{/if}
		</h1>
	</div>
	{@render children()}
</section>
