<script lang="ts">
	import { Empty } from '#lib/components/state/index.js';
	import OrganizationPrompt from '#lib/features/organization/OrganizationPrompt.svelte';
	import { m } from '#lib/paraglide/messages.js';
</script>

<svelte:head>
	<title>{m.area_employer_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<h1 class="text-3xl font-extrabold tracking-tight">{m.area_employer_title()}</h1>
	<OrganizationPrompt area="employer" />
	<Empty description={m.area_empty_body()} />
</div>
