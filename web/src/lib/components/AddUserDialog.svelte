<script lang="ts">
	import { createForm } from '@formisch/svelte';
	import * as Card from '#lib/components/ui/card/index.ts';
	import * as Form from '#lib/components/ui/form/index.ts';
	import * as Select from '#lib/components/ui/select/index.ts';
	import { FieldGroup, FieldError } from '#lib/components/ui/field/index.ts';
	import { Button } from '#lib/components/ui/button/index.ts';
	import { Input } from '#lib/components/ui/input/index.ts';
	import { Switch } from '#lib/components/ui/switch/index.ts';
	import FormField from '#lib/components/form/FormField.svelte';
	import { SetupSchema } from '#lib/types/forms/auth.ts';

	type Props = {
		form: { username: string; externalID: string; isPublic: boolean; error: string } | null;
	};

	let { form }: Props = $props();

	const roles = [
		{ label: 'Admin', value: 'ADMIN' },
		{ label: 'User', value: 'USER' }
	];

	// It's ok, we want to reference it only at mount.
	// svelte-ignore state_referenced_locally
	const setupForm = createForm({
		schema: SetupSchema,
		initialInput: {
			username: form?.username ?? '',
			password: '',
			externalID: form?.externalID ?? '',
			role: 'ADMIN',
			isPublic: form?.isPublic ?? false
		}
	});
</script>

<Card.Root class="w-full">
	<Card.Header>
		<Card.Title>Setup your first admin user</Card.Title>
	</Card.Header>
	<Card.Content>
		<Form.Root
			of={setupForm}
			method="POST"
			id="add-user-form"
			onsubmit={(_, e) => (e.target as HTMLFormElement).submit()}
		>
			<FieldGroup>
				<FieldGroup class="flex flex-row">
					<FormField of={setupForm} path={['username']} label="Username">
						{#snippet children({ inputProps, field })}
							<Input {...inputProps} name="username" value={field.input} autocomplete="username" />
						{/snippet}
					</FormField>

					<FormField of={setupForm} path={['password']} label="Password">
						{#snippet children({ inputProps, field })}
							<Input
								{...inputProps}
								name="password"
								type="password"
								value={field.input}
								autocomplete="new-password"
							/>
						{/snippet}
					</FormField>
				</FieldGroup>

				<FieldGroup class="flex flex-row">
					<FormField of={setupForm} path={['externalID']} label="External ID">
						{#snippet children({ inputProps, field })}
							<Form.Description>Your Navidrome's ID</Form.Description>
							<Input {...inputProps} name="externalID" value={field.input} autocomplete="off" />
						{/snippet}
					</FormField>

					<FormField of={setupForm} path={['role']} label="Role" custom>
						{#snippet children({ inputProps, field })}
							<Form.Description>Admins can do everything.</Form.Description>
							<input type="hidden" name="role" value={field.input} />
							<Select.Root type="single" items={roles} value={field.input} disabled>
								<Select.Trigger {...inputProps} name={undefined}>
									<Select.Value placeholder="Choose role" />
								</Select.Trigger>
								<Select.Content>
									<Select.Group>
										{#each roles as role (role.value)}
											<Select.Item value={role.value} label={role.label}>
												{role.label}
											</Select.Item>
										{/each}
									</Select.Group>
								</Select.Content>
							</Select.Root>
						{/snippet}
					</FormField>
				</FieldGroup>

				<FormField of={setupForm} path={['isPublic']} label="Public" custom>
					{#snippet children({ inputProps, field })}
						<Form.Description>If enabled, your profile is visible by everyone.</Form.Description>
						<input type="hidden" name="isPublic" value={String(field.input ?? false)} />
						<Switch
							{...inputProps}
							name={undefined}
							checked={field.input ?? false}
							onCheckedChange={(checked) => field.onInput(checked)}
						/>
					{/snippet}
				</FormField>
			</FieldGroup>
		</Form.Root>
	</Card.Content>
	<Card.Footer class="flex flex-col items-end gap-2">
		<Button type="submit" form="add-user-form" disabled={setupForm.isSubmitting}>Create</Button>
		{#if form?.error}
			<FieldError>{form.error}</FieldError>
		{/if}
	</Card.Footer>
</Card.Root>
