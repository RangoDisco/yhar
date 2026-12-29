<script lang="ts">
	import { Button } from '#lib/components/ui/button/index.ts';
	import { ImageUp } from '@lucide/svelte';
	import { toast } from 'svelte-sonner';
	import ContentPicture from '#lib/components/ContentPicture.svelte';
	import type { ContentType, Image } from '#lib/types/content.ts';

	type Props = {
		pictureUrl: string | null;
		alt: string;
		contentType: ContentType;
		field?: { input: number | undefined; onInput: (value: number) => void };
	};

	let { pictureUrl, alt, contentType, field }: Props = $props();

	let input = $state<HTMLInputElement | null>(null);
	let uploaded = $state<Image | null>(null);
	const src = $derived(
		uploaded && uploaded.id === field?.input ? `/images/${uploaded.path}` : pictureUrl
	);

	const handleChange = async (): Promise<void> => {
		const file = input?.files?.[0];
		if (!file) {
			return;
		}

		try {
			const res = await uploadImage(file);
			toast.success('Image uploaded successfully!');

			const newImage: Image = await res.json();
			uploaded = newImage;
			field?.onInput(newImage.id);
		} catch {
			toast.error('Unable to upload image');
		}
	};

	const uploadImage = async (file: File): Promise<Response> => {
		const formData = new FormData();
		formData.append('image', file);

		const res = await fetch('/_api/admin/images/upload', {
			method: 'POST',
			body: formData
		});

		if (!res.ok) {
			throw new Error('Unable to upload image!');
		}

		return res;
	};
</script>

<div class="relative max-w-fit">
	{#key src}
		<ContentPicture
			class="peer h-48 w-48 max-w-fit border border-input md:h-56 md:w-56"
			{src}
			{contentType}
			{alt}
		/>
	{/key}

	<Button
		variant="outline"
		size="icon"
		aria-label="Upload Image"
		class="invisible absolute right-1 bottom-1 cursor-pointer peer-hover:visible hover:visible"
		onclick={() => input?.click()}
	>
		<ImageUp />
	</Button>

	<input
		bind:this={input}
		type="file"
		onchange={handleChange}
		accept="image/png, image/jpeg, image/gif, image/webp"
		class="hidden"
	/>
</div>
