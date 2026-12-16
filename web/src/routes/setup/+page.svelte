<script lang="ts">
    import AddUserDialog from "#lib/components/AddUserDialog.svelte";
    import SvelteHead from "#lib/components/SvelteHead.svelte";
    import type {PageProps} from "./$types";

    const {data, form}: PageProps = $props();
</script>

<SvelteHead title="Setup" description="Initial setup"/>
<div class="flex mx-auto w-full max-w-3xl justify-center items-center p-6">
    <AddUserDialog {data} {form} />
</div>
