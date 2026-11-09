<script lang="ts">
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { oauthProviders, oauthStartHref } from './navigation';

	let {
		role,
		next = null,
		ageConfirmed = false,
		showAgeHint = false
	}: {
		role?: string;
		next?: string | null;
		ageConfirmed?: boolean;
		showAgeHint?: boolean;
	} = $props();

	const labels = { google: m.auth_continue_google, linkedin: m.auth_continue_linkedin };
</script>

{#if oauthProviders.length > 0}
	<div class="flex flex-col gap-3">
		<div class="flex items-center gap-3 text-xs text-muted-foreground uppercase">
			<span class="h-px flex-1 bg-border"></span>
			{m.auth_or()}
			<span class="h-px flex-1 bg-border"></span>
		</div>
		{#each oauthProviders as provider (provider)}
			<!-- A full-page navigation to the gateway (API §4.9), not a SvelteKit route. -->
			<Button
				variant="outline"
				onclick={() =>
					window.location.assign(oauthStartHref(provider, { role, next, ageConfirmed }))}
			>
				{labels[provider]()}
			</Button>
		{/each}
		{#if showAgeHint}
			<p class="text-xs text-muted-foreground">{m.auth_oauth_age_hint()}</p>
		{/if}
	</div>
{/if}
