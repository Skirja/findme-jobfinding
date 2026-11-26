<script lang="ts">
	import Meta from '#lib/components/seo/Meta.svelte';
	import LandingPage from '#lib/features/landing/LandingPage.svelte';
	import { m } from '#lib/paraglide/messages.js';
</script>

<Meta title={m.home_meta_title()} description={m.home_meta_description()} path="/" />

<LandingPage />
