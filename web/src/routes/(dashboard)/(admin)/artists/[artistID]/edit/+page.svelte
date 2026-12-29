<script lang="ts">
	import { createForm, reset, type SubmitHandler } from '@formisch/svelte';
	import { UpdateArtistSchema } from '#lib/types/forms/content.ts';
	import * as Card from '#lib/components/ui/card/index.ts';
	import * as Form from '#lib/components/ui/form/index.ts';
	import * as Field from '#lib/components/ui/field/index.ts';
	import { Button } from '#lib/components/ui/button/index.ts';
	import { Input } from '#lib/components/ui/input/index.ts';
	import UploadableImage from '#lib/components/top/UploadableImage.svelte';
	import dayjs from 'dayjs';
	import relativeTime from 'dayjs/plugin/relativeTime';
	import FormField from '#lib/components/form/FormField.svelte';
	import { Spinner } from '#lib/components/ui/spinner/index.ts';

	dayjs.extend(relativeTime);

	let { data } = $props();

	let pictureUrl = $derived(data.artist.picture?.path);
	let submitError = $state<string | null>(null);

	// It's ok, we want to reference it only at mount.
	// svelte-ignore state_referenced_locally
	const form = createForm({
		schema: UpdateArtistSchema,
		initialInput: {
			name: data.artist.name,
			musicbrainzID: data.artist.musicBrainzID ?? undefined,
			imageID: data.artist.picture?.id
		}
	});

	const onsubmit: SubmitHandler<typeof UpdateArtistSchema> = async (output) => {
		const res = await fetch(`/_api/admin/artists/${data.artist.id}`, {
			method: 'PATCH',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(output)
		});

		if (!res.ok) {
			const errRes = await res.json();
			submitError = errRes.error.message ?? 'Unable to update artist';
			return;
		}

		history.back();
	};
</script>

<div class="flex h-full w-full items-center justify-center">
	<Card.Root class="mx-auto h-fit w-full sm:max-w-6xl">
		<Card.Header>
			<Card.Title class="text-2xl">Edit</Card.Title>
			<Card.Description>Artist details</Card.Description>
		</Card.Header>
		<Card.Content class="flex flex-col gap-6">
			<Form.Root of={form} {onsubmit} id="update-artist-form" class="flex flex-col gap-4">
				<Field.Group class="flex flex-col gap-6 md:flex-row">
					<FormField of={form} path={['imageID']} label="Cover" class="w-fit">
						{#snippet children({ field })}
							<UploadableImage
								pictureUrl={pictureUrl ? `/images/${pictureUrl}` : null}
								contentType="artists"
								alt={data.artist.name}
								{field}
							/>
						{/snippet}
					</FormField>

					<Field.Group class="flex flex-col gap-6">
						<FormField of={form} path={['name']} label="Name">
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
					</Field.Group>
				</Field.Group>
			</Form.Root>

			<div class="flex flex-col gap-4">
				<div class="flex flex-col gap-2">
					<span class="text-sm text-muted-foreground">Created</span>
					<span>{dayjs(data.artist.createdAt).format('YYYY-MM-DD HH:mm')}</span>
				</div>
				<div class="flex flex-col gap-2">
					<span class="text-sm text-muted-foreground">Last updated</span>
					<span>{dayjs(data.artist.updatedAt).format('YYYY-MM-DD HH:mm')}</span>
				</div>
			</div>
		</Card.Content>
		<Card.Footer class="flex flex-col items-end gap-2">
			<Field.Field orientation="horizontal" class="flex items-end justify-end">
				<Button type="button" variant="outline" onclick={() => reset(form)}>Reset</Button>
				<Button type="submit" form="update-artist-form" disabled={form.isSubmitting}>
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
