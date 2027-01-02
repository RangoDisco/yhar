<script lang="ts">
	import * as Card from '#lib/components/ui/card/index.ts';
	import * as Form from '#lib/components/ui/form/index.ts';
	import { Input } from '#lib/components/ui/input/index.ts';
	import { Button } from '#lib/components/ui/button/index.ts';
	import { FieldGroup, FieldError } from '#lib/components/ui/field/index.ts';
	import FormField from '#lib/components/form/FormField.svelte';
	import { createForm, reset, type SubmitHandler } from '@formisch/svelte';
	import { ListenBrainzImportSchema } from '#lib/types/forms/content.ts';
	import { toast } from 'svelte-sonner';

	let submitError = $state<string | null>(null);

	const listenBrainzImportForm = createForm({
		schema: ListenBrainzImportSchema
	});

	const onsubmit: SubmitHandler<typeof ListenBrainzImportSchema> = async (output) => {
		submitError = null;
		const formData = new FormData();
		formData.append('file', output.file);

		const res = await fetch(`/_api/imports/listenbrainz`, {
			method: 'POST',
			body: formData
		});

		if (!res.ok) {
			const errRes = await res.json();
			submitError = errRes?.error?.message ?? 'Unable to upload file.';
			return;
		}

		reset(listenBrainzImportForm);
		toast.success(
			'File uploaded successfully! Full import could take from a few minutes to a few centuries :)'
		);
	};
</script>

<Card.Root class="mx-auto w-150">
	<Card.Header>
		<Card.Title>Import your ListenBrainz data</Card.Title>
	</Card.Header>
	<Card.Content>
		<Form.Root of={listenBrainzImportForm} {onsubmit} id="import-listenbrainz-form">
			<FieldGroup>
				<FormField of={listenBrainzImportForm} path={['file']} label="Export file">
					{#snippet children({ inputProps })}
						<Input {...inputProps} type="file" name="file" accept=".zip" />
					{/snippet}
				</FormField>
			</FieldGroup>
		</Form.Root>
	</Card.Content>
	<Card.Footer class="flex flex-col items-end gap-2">
		<Button
			type="submit"
			form="import-listenbrainz-form"
			disabled={listenBrainzImportForm.isSubmitting}>Import</Button
		>
		{#if submitError}
			<FieldError>{submitError}</FieldError>
		{/if}
	</Card.Footer>
</Card.Root>
