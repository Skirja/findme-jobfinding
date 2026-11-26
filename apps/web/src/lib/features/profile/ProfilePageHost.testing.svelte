<script lang="ts">
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import ProfilePage from './ProfilePage.svelte';

	/* Test-only host of the profile page (TC-UX-408): the tooltip provider of the root layout. */
</script>

<Tooltip.Provider>
	<ProfilePage />
</Tooltip.Provider>
