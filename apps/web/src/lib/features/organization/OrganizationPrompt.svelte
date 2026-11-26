<script lang="ts">
	import Building2Icon from '@lucide/svelte/icons/building-2';
	import { resolve } from '$app/paths';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { Loading } from '#lib/components/state/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { createMyOrganizationQuery, lastNoOrganization } from './queries';

	/**
	 * Dashboard card of an employer or campus user: the onboarding call to action when the
	 * account has no organization yet, otherwise a link to manage it.
	 */
	let { area }: { area: 'employer' | 'campus' } = $props();

	const org = createMyOrganizationQuery();
	// Kept through a refetch, so the prompt does not flash a skeleton (`lastNoOrganization`).
	const missing = $derived.by(lastNoOrganization(org));
	const href = $derived(resolve(localized(`/${area}/organization`)));
</script>

{#if missing}
	<div
		class="flex flex-col items-start gap-3 rounded-xl border border-primary/30 bg-primary/5 p-6"
		data-testid="organization-prompt"
	>
		<Building2Icon class="size-8 text-primary" aria-hidden="true" />
		<h2 class="text-lg font-semibold">{m.org_prompt_title()}</h2>
		<p class="text-sm text-muted-foreground">{m.org_prompt_body()}</p>
		<a {href} class={buttonVariants()}>{m.org_prompt_action()}</a>
	</div>
{:else if org.isPending}
	<Loading rows={1} />
{:else if org.data}
	<a {href} class="{buttonVariants({ variant: 'outline' })} max-sm:min-h-11">
		<Building2Icon aria-hidden="true" />
		{m.org_dashboard_manage()} · {org.data.name}
	</a>
{/if}
