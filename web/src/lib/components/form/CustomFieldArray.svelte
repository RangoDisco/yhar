<!--Temporary non-generic component to workaround template bloating-->
<script lang="ts">
	import { FieldArray, type FormStore } from '@formisch/svelte';
	import * as Field from '#lib/components/ui/field/index.ts';
	import * as Form from '#lib/components/ui/form/index.ts';
	import ContentPicture from '#lib/components/ContentPicture.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import { X } from '@lucide/svelte';
	import { UpdateAlbumSchema, type ArtistMetadata } from '#lib/types/forms/content.ts';

	type Props = {
		form: FormStore<typeof UpdateAlbumSchema>;
		artistPickerOpen: boolean;
		selectedArtists: ArtistMetadata[];
		removeArtist: (index: number) => void;
	};
	let {
		form,
		artistPickerOpen = $bindable(false),
		removeArtist,
		selectedArtists
	}: Props = $props();
</script>

<FieldArray of={form} path={['artistIDs']}>
	{#snippet children(fieldArray)}
		<Field.Set class="gap-4">
			<Form.Legend variant="label" class="text-muted-foreground">Artists</Form.Legend>
			<Field.Group class="gap-2">
				{#each fieldArray.items as item, index (item)}
					<Form.Field of={form} path={['artistIDs', index]}>
						{#snippet children(field)}
							{@const ar = selectedArtists.find((a) => a.id === field.input)}
							<div class="flex items-center gap-3 rounded-lg border p-2">
								<ContentPicture
									class="h-9 w-9 shrink-0"
									src={ar?.picture?.path ? `/images/${ar.picture.path}` : null}
									alt={ar?.name ?? 'Artist'}
									contentType="artists"
								/>
								<span class="flex-1 truncate text-sm">
									{ar?.name ?? `Artist #${field.input}`}
								</span>
								{#if fieldArray.items.length > 1}
									<Button
										type="button"
										variant="ghost"
										size="icon-sm"
										onclick={() => removeArtist(index)}
										aria-label={`Remove ${ar?.name ?? `artist ${index + 1}`}`}
									>
										<X />
									</Button>
								{/if}
							</div>
						{/snippet}
					</Form.Field>
				{/each}
				<Button
					type="button"
					variant="outline"
					size="sm"
					onclick={() => (artistPickerOpen = true)}
					disabled={fieldArray.items.length >= 5}
				>
					Add Artist
				</Button>
			</Field.Group>
			<Field.Error errors={fieldArray.errors?.map((message) => ({ message }))} />
		</Field.Set>
	{/snippet}
</FieldArray>
