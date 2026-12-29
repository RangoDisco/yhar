<script lang="ts">
	import {
		createForm,
		reset,
		insert,
		remove,
		type SubmitHandler,
		getInput
	} from '@formisch/svelte';
	import { type ArtistMetadata, UpdateAlbumSchema } from '#lib/types/forms/content.ts';
	import * as Card from '#lib/components/ui/card/index.ts';
	import * as Form from '#lib/components/ui/form/index.ts';
	import * as Field from '#lib/components/ui/field/index.ts';
	import * as Select from '#lib/components/ui/select/index.ts';
	import { Button } from '#lib/components/ui/button/index.ts';
	import { Input } from '#lib/components/ui/input/index.ts';
	import UploadableImage from '#lib/components/top/UploadableImage.svelte';
	import dayjs from 'dayjs';
	import relativeTime from 'dayjs/plugin/relativeTime';
	import ContentPicker from '#lib/components/ContentPicker.svelte';
	import FormField from '#lib/components/form/FormField.svelte';
	import CustomFieldArray from '#lib/components/form/CustomFieldArray.svelte';
	import { Spinner } from '#lib/components/ui/spinner/index.ts';

	dayjs.extend(relativeTime);

	const types = [
		{ label: 'Album', value: 'ALBUM' },
		{ label: 'EP', value: 'EP' },
		{ label: 'Single', value: 'SINGLE' },
		{ label: 'Compilation', value: 'COMPILATION' }
	];

	let { data } = $props();

	// It's ok, we want to reference it only at mount.
	// svelte-ignore state_referenced_locally
	let selectedArtists = $state<ArtistMetadata[]>(data.album.artists);
	let artistPickerOpen = $state(false);
	let pictureUrl = $derived(data.album.picture?.path);
	let submitError = $state<string | null>(null);

	// It's ok, we want to reference it only at mount.
	// svelte-ignore state_referenced_locally
	const form = createForm({
		schema: UpdateAlbumSchema,
		initialInput: {
			title: data.album.title,
			musicbrainzID: data.album.musicBrainzID ?? undefined,
			imageID: data.album.picture?.id,
			type: data.album.type,
			artistIDs:
				data.album.artists.length > 0 ? data.album.artists?.map((artist) => artist?.id) : []
		}
	});
	const selectArtistsIDs = $derived(getInput(form, { path: ['artistIDs'] }) ?? []);

	const addArtist = (artist: ArtistMetadata) => {
		if (selectArtistsIDs.includes(artist.id)) return;
		selectedArtists.push(artist);
		insert(form, { path: ['artistIDs'], initialInput: artist.id });
	};

	const removeArtist = (index: number) => {
		remove(form, { path: ['artistIDs'], at: index });
	};

	const onsubmit: SubmitHandler<typeof UpdateAlbumSchema> = async (output) => {
		const res = await fetch(`/_api/admin/albums/${data.album.id}`, {
			method: 'PATCH',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(output)
		});

		if (!res.ok) {
			const errRes = await res.json();
			submitError = errRes.error.message ?? 'Unable to update album';
			return;
		}

		history.back();
	};
</script>

<div class="flex h-full w-full items-center justify-center">
	<Card.Root class="mx-auto h-fit w-full sm:max-w-6xl">
		<Card.Header>
			<Card.Title class="text-2xl">Edit</Card.Title>
			<Card.Description>Album details</Card.Description>
		</Card.Header>
		<Card.Content class="flex flex-col gap-6">
			<Form.Root of={form} {onsubmit} id="update-album-form" class="flex flex-col gap-4">
				<Field.Group class="flex flex-col gap-6 md:flex-row">
					<FormField of={form} path={['imageID']} label="Cover" class="w-fit">
						{#snippet children({ field })}
							<UploadableImage
								pictureUrl={pictureUrl ? `/images/${pictureUrl}` : null}
								contentType="albums"
								alt={data.album.title}
								{field}
							/>
						{/snippet}
					</FormField>

					<Field.Group class="flex flex-col gap-6">
						<FormField of={form} path={['title']} label="Title">
							{#snippet children({ inputProps, field })}
								<Input {...inputProps} value={field.input} placeholder="Title" autocomplete="off" />
							{/snippet}
						</FormField>

						<FormField of={form} path={['musicbrainzID']} label="Musicbrainz ID">
							{#snippet children({ inputProps, field })}
								<Input
									{...inputProps}
									value={field.input}
									placeholder="Musicbrainz ID"
									autocomplete="off"
								/>
							{/snippet}
						</FormField>

						<FormField of={form} path={['type']} label="Type" custom>
							{#snippet children({ inputProps: props, field })}
								<Select.Root
									type="single"
									value={field.input ?? ''}
									onValueChange={(value) => field.onInput(value)}
								>
									<Select.Trigger {...props} class="min-w-30">
										<Select.Value placeholder="Select" />
									</Select.Trigger>
									<Select.Content>
										<Select.Group>
											<Select.Item value="UNKNOWN" label="Unknown">Unknown</Select.Item>
										</Select.Group>
										<Select.Separator />
										<Select.Group>
											{#each types as type (type.value)}
												<Select.Item value={type.value} label={type.label}>
													{type.label}
												</Select.Item>
											{/each}
										</Select.Group>
									</Select.Content>
								</Select.Root>
							{/snippet}
						</FormField>
					</Field.Group>
				</Field.Group>
				<CustomFieldArray {form} {selectedArtists} bind:artistPickerOpen {removeArtist} />
			</Form.Root>

			<ContentPicker
				bind:open={artistPickerOpen}
				selected={selectArtistsIDs}
				contentType="artists"
				onSelect={(res) =>
					addArtist({
						id: Number(res.contentID),
						name: res.title,
						picture: { path: res.path }
					})}
			/>

			<div class="flex flex-col gap-4">
				<div class="flex flex-col gap-2">
					<span class="text-sm text-muted-foreground">Created</span>
					<span>{dayjs(data.album.createdAt).format('YYYY-MM-DD HH:mm')}</span>
				</div>
				<div class="flex flex-col gap-2">
					<span class="text-sm text-muted-foreground">Last updated</span>
					<span>{dayjs(data.album.updatedAt).format('YYYY-MM-DD HH:mm')}</span>
				</div>
			</div>
		</Card.Content>
		<Card.Footer class="flex flex-col items-end gap-2">
			<Field.Field orientation="horizontal" class="flex items-end justify-end">
				<Button type="button" variant="outline" onclick={() => reset(form)}>Reset</Button>
				<Button type="submit" form="update-album-form" disabled={form.isSubmitting}>
					{#if form.isSubmitting}
						<Spinner color="white" />
					{:else}
						Submit
					{/if}
				</Button>
			</Field.Field>
			{#if submitError}
				<span class="text-sm text-destructive">{submitError}</span>
			{/if}
		</Card.Footer>
	</Card.Root>
</div>
