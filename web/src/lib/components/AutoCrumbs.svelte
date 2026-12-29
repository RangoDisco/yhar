<!--I highly dislike this component TODO: refactor-->
<script lang="ts">
	import { page } from '$app/state';
	import {
		Breadcrumb,
		BreadcrumbList,
		BreadcrumbItem,
		BreadcrumbLink,
		BreadcrumbSeparator,
		BreadcrumbPage
	} from '#lib/components/ui/breadcrumb/index.ts';

	type BreadcrumbItem = {
		href: string | null;
		label: string;
	};

	const user = $derived(page.data.targetUser ?? page.data.user);
	const base = $derived(`/users/${user?.id}`);

	const items = $derived.by(() => {
		const parts = page.url.pathname.split('/').filter(Boolean);
		const result: BreadcrumbItem[] = [
			{ href: '/', label: 'Stats' },
			{
				href: `${base}/top`,
				label: user?.username
			}
		];

		if (parts.length > 3) {
			const part = parts[3];
			result.push({
				href: `${base}/top/${part}`,
				label: `${part.charAt(0).toUpperCase()}${part.slice(1)}`
			});

			if (parts.length > 4) {
				switch (part) {
					case 'albums':
						result.push({
							href: `${base}/top/albums/${parts[4]}`,
							label: page.data.album.title
						});
						break;
					case 'artists':
						result.push({
							href: `${base}/top/artists/${parts[4]}`,
							label: page.data.artist.name
						});
						break;
					case 'tracks':
						result.push({
							href: `${base}/top/tracks/${parts[4]}`,
							label: page.data.track.title
						});
						break;
				}
			}
		}

		if (page.route.id?.endsWith('/edit')) {
			const [type, id] = parts;
			result.push(
				{
					href: `${base}/top/${type}`,
					label: `${type.charAt(0).toUpperCase()}${type.slice(1)}`
				},
				{
					href: `${base}/top/${type}/${id}`,
					label: type === 'albums' ? page.data.album.title : page.data.artist.name
				},
				{ href: page.url.pathname, label: 'Edit' }
			);
		}

		return result;
	});
</script>

<Breadcrumb>
	<BreadcrumbList>
		{#each items as item, i (item.href)}
			<BreadcrumbItem>
				{#if i < items.length - 1}
					<BreadcrumbLink href={item.href}>{item.label}</BreadcrumbLink>
				{:else}
					<BreadcrumbPage>{item.label}</BreadcrumbPage>
				{/if}
			</BreadcrumbItem>

			{#if i < items.length - 1}
				<BreadcrumbSeparator />
			{/if}
		{/each}
	</BreadcrumbList>
</Breadcrumb>
