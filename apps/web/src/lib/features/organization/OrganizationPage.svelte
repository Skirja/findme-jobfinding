<script lang="ts">
	import ExternalLinkIcon from '@lucide/svelte/icons/external-link';
	import { resolve } from '$app/paths';
	import * as Card from '#lib/components/ui/card/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import SectionCard from '#lib/features/profile/SectionCard.svelte';
	import { isApiError } from '#lib/api/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import AcademicForm from './AcademicForm.svelte';
	import CultureForm from './CultureForm.svelte';
	import { canManage } from './labels';
	import LogoUpload from './LogoUpload.svelte';
	import MemberList from './MemberList.svelte';
	import OrganizationForm from './OrganizationForm.svelte';
	import PhotoGallery from './PhotoGallery.svelte';
	import { createMyOrganizationQuery, isNoOrganization } from './queries';
	import type { OrganizationType } from './types';
	import VerificationCard from './VerificationCard.svelte';

	/**
	 * The organization area of an employer (company) or campus user: the onboarding wizard when
	 * the account has no organization yet (create → logo), otherwise the profile editor, gallery,
	 * extension, verification and members. Members who are not managers see it read-only.
	 */
	let { type }: { type: OrganizationType } = $props();

	const org = createMyOrganizationQuery();
	/** Wizard step after creating: the logo step, then the editor. */
	let logoStep = $state(false);
	const title = $derived(type === 'company' ? m.org_title_company() : m.org_title_campus());
</script>

<svelte:head>
	<title>{title} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-4xl flex-col gap-6">
	{#if org.isPending}
		<h1 class="text-3xl font-extrabold tracking-tight">{title}</h1>
		<Loading variant="detail" rows={6} />
	{:else if org.isError && isNoOrganization(org.error)}
		<Card.Root class="mx-auto w-full max-w-2xl">
			<Card.Header>
				<p class="text-sm text-muted-foreground">{m.org_onboarding_step({ step: 1, total: 2 })}</p>
				<h1 class="text-2xl font-bold">
					{type === 'company' ? m.org_onboarding_title_company() : m.org_onboarding_title_campus()}
				</h1>
				<Card.Description>{m.org_onboarding_body()}</Card.Description>
			</Card.Header>
			<Card.Content>
				<OrganizationForm {type} onCreated={() => (logoStep = true)} />
			</Card.Content>
		</Card.Root>
	{:else if org.isError && isApiError(org.error) && org.error.code === 'ROLE_NOT_ALLOWED'}
		<Forbidden asPageHeading />
	{:else if org.isError}
		<h1 class="text-3xl font-extrabold tracking-tight">{title}</h1>
		<ErrorState error={org.error} retry={() => org.refetch()} />
	{:else if org.data && logoStep}
		{@const o = org.data}
		<Card.Root class="mx-auto w-full max-w-2xl">
			<Card.Header>
				<p class="text-sm text-muted-foreground">{m.org_onboarding_step({ step: 2, total: 2 })}</p>
				<h1 class="text-2xl font-bold">{m.org_onboarding_logo_title()}</h1>
				<Card.Description>{m.org_onboarding_logo_body()}</Card.Description>
			</Card.Header>
			<Card.Content class="flex flex-col gap-6">
				<LogoUpload url={o.logo_url} name={o.name} />
				<div class="flex gap-2">
					<Button onclick={() => (logoStep = false)}>{m.org_onboarding_finish()}</Button>
					{#if !o.logo_url}
						<Button variant="ghost" onclick={() => (logoStep = false)}>
							{m.org_onboarding_skip()}
						</Button>
					{/if}
				</div>
			</Card.Content>
		</Card.Root>
	{:else if org.data}
		{@const o = org.data}
		{@const editable = canManage(o.type, o.my_role)}
		<div class="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
			<div class="flex flex-col gap-1">
				<h1 class="text-3xl font-extrabold tracking-tight">{title}</h1>
				<p class="text-muted-foreground">{m.org_subtitle()}</p>
			</div>
			<a
				href={resolve(localized(`/organizations/${o.slug}`))}
				class={buttonVariants({ variant: 'outline' })}
			>
				<ExternalLinkIcon aria-hidden="true" />
				{m.org_public_link()}
			</a>
		</div>

		{#if !editable}
			<p class="rounded-lg border bg-muted/50 px-4 py-3 text-sm">{m.org_readonly_note()}</p>
		{/if}

		<VerificationCard organization={o} />

		<SectionCard title={m.org_basics_title()}>
			<div class="flex flex-col gap-6">
				<LogoUpload url={o.logo_url} name={o.name} disabled={!editable} />
				{#if editable}
					{#key o.id}
						<OrganizationForm {type} organization={o} />
					{/key}
				{:else}
					<p class="font-semibold">{o.name}</p>
					{#if o.description}
						<p class="text-sm whitespace-pre-line text-muted-foreground">{o.description}</p>
					{/if}
				{/if}
			</div>
		</SectionCard>

		<PhotoGallery organization={o} canEdit={editable} />

		{#if editable}
			{#if o.type === 'company'}
				<SectionCard title={m.org_culture_title()} description={m.org_culture_desc()}>
					<CultureForm organization={o} />
				</SectionCard>
			{:else}
				<SectionCard title={m.org_academic_title()} description={m.org_academic_desc()}>
					<AcademicForm organization={o} />
				</SectionCard>
			{/if}
		{/if}

		<MemberList organization={o} />
	{/if}
</div>
