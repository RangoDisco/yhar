<script lang="ts">
    import ContentListWrapper from "#lib/components/top/ContentListWrapper.svelte";
    import HistoryListItem from "#lib/components/top/tracks/HistoryListItem.svelte";
    import type {Scrobble} from "#lib/types/content.ts";
    import {toast} from "svelte-sonner";

    type Props = {
        scrobbles: Scrobble[];
        url: string | null;
        parentType: "artists" | "albums";
        shouldShowDeleteButton?: boolean;
    };

    let {scrobbles, url = $bindable(null), parentType, shouldShowDeleteButton = $bindable(true)}: Props = $props();

    const handleDelete = async (id: string) => {
        const initialState = scrobbles;
        scrobbles = scrobbles.filter((scrobble) => scrobble.id !== id);
        const res = await fetch(`/_api/scrobbles/${id}`, {
            method: "DELETE"
        });
        if (!res.ok) {
            scrobbles = initialState;
            toast.error("Unable to delete scrobble");
            return;
        }
        toast.success("Scrobble deleted successfully!");
    };
</script>

<ContentListWrapper title="History" {url}>
    <div class="flex w-full flex-col gap-2">
        {#each scrobbles as scrobble}
            <HistoryListItem {scrobble} {parentType} handleDelete={handleDelete} shouldShowDeleteButton={shouldShowDeleteButton}/>
        {/each}
    </div>
</ContentListWrapper>
