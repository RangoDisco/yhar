<script lang="ts">
	import GalleryVerticalEndIcon from '@lucide/svelte/icons/gallery-vertical-end';
	import { FieldGroup, FieldError } from '#lib/components/ui/field/index.ts';
	import { Input } from '#lib/components/ui/input/index.ts';
	import { Button } from '#lib/components/ui/button/index.ts';
	import * as Form from '#lib/components/ui/form/index.ts';
	import FormField from '#lib/components/form/FormField.svelte';
	import type { PageProps } from './$types';
	import SvelteHead from '#lib/components/SvelteHead.svelte';
	import { createForm } from '@formisch/svelte';
	import { LoginSchema } from '#lib/types/forms/auth.ts';

	let { form }: PageProps = $props();

	// svelte-ignore state_referenced_locally
	const loginForm = createForm({
		schema: LoginSchema,
		initialInput: { username: form?.username ?? '', password: '' }
	});
</script>

<SvelteHead title="Login" description="Login to your Yhar account" />
<div class="mx-auto w-full max-w-2xl justify-center p-6 md:w-lg 2xl:w-xl">
	<Form.Root
		of={loginForm}
		method="POST"
		onsubmit={(_, e) => (e.target as HTMLFormElement).submit()}
	>
		<FieldGroup>
			<div class="flex flex-col items-center gap-2 text-center">
				<a href="##" class="flex flex-col items-center gap-2 font-medium">
					<div class="flex size-8 items-center justify-center rounded-md">
						<GalleryVerticalEndIcon class="size-6" />
					</div>
					<span class="sr-only">Yhar</span>
				</a>
				<h1 class="text-xl font-bold">Yhar</h1>
			</div>
			<FormField of={loginForm} path={['username']} label="Username">
				{#snippet children({ inputProps, field })}
					<Input {...inputProps} name="username" value={field.input} autocomplete="username" />
				{/snippet}
			</FormField>

			<FormField of={loginForm} path={['password']} label="Password">
				{#snippet children({ inputProps, field })}
					<Input
						{...inputProps}
						name="password"
						type="password"
						value={field.input}
						autocomplete="current-password"
					/>
				{/snippet}
			</FormField>
			<Button type="submit" disabled={loginForm.isSubmitting}>Login</Button>
			{#if form?.error}
				<FieldError>{form.error}</FieldError>
			{/if}
		</FieldGroup>
	</Form.Root>
</div>
