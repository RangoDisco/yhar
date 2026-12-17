<script lang="ts">
	import AddUserDialog from '#lib/components/AddUserDialog.svelte';
	import SvelteHead from '#lib/components/SvelteHead.svelte';
	import type { PageProps } from './$types';

	const { form }: PageProps = $props();
</script>

<SvelteHead title="Setup" description="Initial setup" />
<div class="mx-auto flex w-full max-w-3xl items-center justify-center p-6">
	<AddUserDialog {form} />
</div>
