<script lang="ts">
	import { page } from '$app/state';
	import ApplicationDetailPage from '#lib/features/applications/ApplicationDetailPage.svelte';
</script>

{#key page.params.application_id}
	<ApplicationDetailPage applicationId={page.params.application_id ?? ''} />
{/key}
