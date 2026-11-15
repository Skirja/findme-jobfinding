<script lang="ts">
	import { page } from '$app/state';
	import ContentEditorPage from '#lib/features/admin/ContentEditorPage.svelte';
</script>

{#key page.params.content_id}
	<ContentEditorPage contentId={page.params.content_id ?? ''} />
{/key}
