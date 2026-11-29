<script lang="ts">
	import { NotFound } from '#lib/components/illustrations/index.js';
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import { resolve } from '$app/paths';
	import { isApiError } from '#lib/api/errors.js';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import PublicProfileView from '#lib/features/profile/PublicProfileView.svelte';
	import { createSeekerProfileQuery } from '#lib/features/profile/queries.js';
	import { m } from '#lib/paraglide/messages.js';
	import { backHref as listHref } from '#lib/url-state.svelte.js';
	import InviteDialog from './InviteDialog.svelte';

	/**
	 * A talent pool candidate's profile (FR-361, FR-212): the authorized read
	 * `GET /users/{user_id}` with skills, experience and skill badges, and the invite action
	 * (FR-362).
	 */
	let { userId }: { userId: string } = $props();

	const profile = createSeekerProfileQuery(() => userId);
	// Back to the talent pool with the filters and page it was left with (H-02).
	const backHref = resolve(listHref('/employer/talent'));
	const notFound = $derived(isApiError(profile.error) && profile.error.status === 404);
	const forbidden = $derived(isApiError(profile.error) && profile.error.status === 403);
	let inviting = $state<{ user_id: string; full_name: string } | null>(null);
</script>

<svelte:head>
	<title>{profile.data?.full_name ?? m.talent_profile_title()} | FINDME</title>
</svelte:head>

<div class="flex w-full flex-col gap-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<a
			href={backHref}
			class="state-layer -ml-3 inline-flex min-h-10 w-fit items-center gap-2 rounded-shape-full px-3 text-label-lg text-primary max-sm:min-h-11"
			data-testid="talent-profile-back"
		>
			<ArrowLeftIcon class="size-[18px]" aria-hidden="true" />
			{m.talent_back()}
		</a>
		{#if profile.data}
			{@const p = profile.data}
			<Button
				onclick={() => (inviting = { user_id: p.user_id, full_name: p.full_name })}
				data-testid="talent-profile-invite"
			>
				{m.talent_invite()}
			</Button>
		{/if}
	</div>

	{#if profile.isPending}
		<Loading variant="detail" rows={6} />
	{:else if forbidden}
		<Forbidden asPageHeading />
	{:else if notFound}
		<Empty title={m.talent_profile_not_found()} description={m.talent_profile_not_found_body()}>
			{#snippet illustration()}<NotFound />{/snippet}
			{#snippet action()}
				<a href={backHref} class={buttonVariants({ variant: 'outline' })}>{m.talent_back()}</a>
			{/snippet}
		</Empty>
	{:else if profile.isError}
		<ErrorState error={profile.error} retry={() => profile.refetch()} />
	{:else if profile.data}
		<PublicProfileView profile={profile.data} />
	{/if}
</div>

<InviteDialog bind:candidate={inviting} />
