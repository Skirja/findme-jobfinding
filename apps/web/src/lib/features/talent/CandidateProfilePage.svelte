<script lang="ts">
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import { resolve } from '$app/paths';
	import { isApiError } from '#lib/api/errors.js';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import PublicProfileView from '#lib/features/profile/PublicProfileView.svelte';
	import { createSeekerProfileQuery } from '#lib/features/profile/queries.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import InviteDialog from './InviteDialog.svelte';

	/**
	 * A talent pool candidate's profile (FR-361, FR-212): the authorized read
	 * `GET /users/{user_id}` with skills, experience and skill badges, and the invite action
	 * (FR-362).
	 */
	let { userId }: { userId: string } = $props();

	const profile = createSeekerProfileQuery(() => userId);
	const backHref = $derived(resolve(localized('/employer/talent')));
	const notFound = $derived(isApiError(profile.error) && profile.error.status === 404);
	const forbidden = $derived(isApiError(profile.error) && profile.error.status === 403);
	let inviting = $state<{ user_id: string; full_name: string } | null>(null);
</script>

<svelte:head>
	<title>{profile.data?.full_name ?? m.talent_profile_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-3xl flex-col gap-6">
	<a
		href={backHref}
		class="flex items-center gap-1 text-sm text-muted-foreground hover:underline"
		data-testid="talent-profile-back"
	>
		<ArrowLeftIcon class="size-4" aria-hidden="true" />
		{m.talent_back()}
	</a>

	{#if profile.isPending}
		<Loading rows={6} />
	{:else if forbidden}
		<Forbidden asPageHeading />
	{:else if notFound}
		<Empty title={m.talent_profile_not_found()} description={m.talent_profile_not_found_body()}>
			{#snippet action()}
				<a href={backHref} class={buttonVariants({ variant: 'outline' })}>{m.talent_back()}</a>
			{/snippet}
		</Empty>
	{:else if profile.isError}
		<ErrorState error={profile.error} retry={() => profile.refetch()} />
	{:else if profile.data}
		{@const p = profile.data}
		<div class="flex justify-end">
			<Button
				onclick={() => (inviting = { user_id: p.user_id, full_name: p.full_name })}
				data-testid="talent-profile-invite"
			>
				{m.talent_invite()}
			</Button>
		</div>
		<PublicProfileView profile={p} />
	{/if}
</div>

<InviteDialog bind:candidate={inviting} />
