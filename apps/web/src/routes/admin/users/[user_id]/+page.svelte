<script lang="ts">
	import { page } from '$app/state';
	import UserDetailPage from '#lib/features/admin/UserDetailPage.svelte';
</script>

{#key page.params.user_id}
	<UserDetailPage userId={page.params.user_id ?? ''} />
{/key}
