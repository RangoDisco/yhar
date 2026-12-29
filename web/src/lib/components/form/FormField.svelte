<!--Custom component because holy the default way of doing it is bloating the template.-->
<script
	lang="ts"
	generics="TSchema extends FormSchema, TFieldPath extends RequiredPath, TCustom extends boolean = false"
>
	import * as Form from '#lib/components/ui/form/index.ts';
	import type { FormControlProps } from '#lib/components/ui/form/context.svelte.ts';
	import type {
		FieldStore,
		FormSchema,
		FormStore,
		RequiredPath,
		ValidPath
	} from '@formisch/svelte';
	import type { Snippet } from 'svelte';
	import type * as v from 'valibot';

	type Props = {
		of: FormStore<TSchema>;
		path: ValidPath<v.InferInput<TSchema>, TFieldPath>;
		label: string;
		children: Snippet<
			[{ inputProps: FormControlProps<TCustom>; field: FieldStore<TSchema, TFieldPath> }]
		>;
		custom?: TCustom;
		class?: string;
	};

	let { class: className, of, path, label, children: fieldChildren, custom }: Props = $props();
</script>

<Form.Field {of} {path} class={className}>
	{#snippet children(field)}
		<Form.Control {custom}>
			{#snippet children({ props })}
				<Form.Label class="text-muted-foreground">{label}</Form.Label>
				{@render fieldChildren({ inputProps: props, field })}
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	{/snippet}
</Form.Field>
