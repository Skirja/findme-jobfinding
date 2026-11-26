<script lang="ts">
	import Building2Icon from '@lucide/svelte/icons/building-2';
	import GraduationCapIcon from '@lucide/svelte/icons/graduation-cap';
	import UserRoundIcon from '@lucide/svelte/icons/user-round';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { Loading } from '#lib/components/state/index.js';
	import AuthCard from '#lib/features/auth/AuthCard.svelte';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { authLink } from '#lib/features/auth/next.js';
	import { orgErrorMessage } from '#lib/features/organization/errors.js';
	import { createAcceptInvitation } from '#lib/features/organization/queries.js';
	import { localized, type LocalizedPath } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session, type Role } from '#lib/session.svelte.js';
	import { toast } from 'svelte-sonner';

	/**
	 * The link of a member invitation email (FR-226). Holding the token proves the address;
	 * the visitor logs in or signs up first (coming back here through `next`), then accepts.
	 * Who can accept is said before anything is clicked (public-27): a company invitation
	 * needs an employer account and a campus invitation a campus account, so a signed-in
	 * seeker or admin is told up front, with a way to log out, instead of after a refusal.
	 */
	const token = $derived(page.url.searchParams.get('token') ?? '');
	const accept = createAcceptInvitation();
	let error = $state<string | null>(null);
	let leaving = $state(false);

	const here = $derived(page.url.pathname + page.url.search);
	// Login and register come back here through `next` (the shared `authLink`); a sign-up link
	// also preselects the account type the invitation needs.
	const withNext = (path: '/login' | '/register', role?: 'employer' | 'campus') =>
		authLink(localized(path), { next: here, role }) as LocalizedPath;

	const ROLE_LABEL: Record<Role, () => string> = {
		seeker: m.auth_role_seeker,
		employer: m.auth_role_employer,
		campus: m.auth_role_campus,
		admin: m.admin_role_admin
	};
	const role = $derived(session.status === 'authenticated' ? session.role : null);
	const canJoin = $derived(role === 'employer' || role === 'campus');

	async function join() {
		error = null;
		try {
			const org = await accept.mutateAsync(token);
			toast.success(m.org_accept_done({ name: org.name }));
			const area = org.type === 'company' ? '/employer/organization' : '/campus/organization';
			await goto(resolve(localized(area)));
		} catch (err) {
			error = orgErrorMessage(err);
		}
	}

	async function logout() {
		leaving = true;
		try {
			await session.logout();
		} finally {
			leaving = false;
		}
	}
</script>

<AuthCard title={m.org_accept_title()} description={m.org_accept_body()}>
	{#if token === ''}
		<FormAlert message={m.org_accept_missing_token()} />
	{:else if session.status === 'loading'}
		<Loading rows={1} />
	{:else}
		<section
			class="flex flex-col gap-2 rounded-shape-md bg-surface-container-low p-4"
			aria-labelledby="invite-requirements"
			data-testid="invite-requirements"
		>
			<h2 id="invite-requirements" class="text-title-sm text-on-surface">
				{m.org_accept_requirements()}
			</h2>
			<ul class="flex flex-col gap-2 text-body-md text-on-surface">
				<li class="flex items-start gap-2">
					<Building2Icon class="mt-0.5 size-5 shrink-0 text-primary" aria-hidden="true" />
					{m.org_accept_requirement_company()}
				</li>
				<li class="flex items-start gap-2">
					<GraduationCapIcon class="mt-0.5 size-5 shrink-0 text-primary" aria-hidden="true" />
					{m.org_accept_requirement_campus()}
				</li>
			</ul>
			<p class="text-body-sm text-on-surface-variant">{m.org_accept_requirement_free()}</p>
		</section>

		{#if session.status === 'anonymous'}
			<p class="text-body-md text-on-surface-variant">{m.org_accept_signed_out()}</p>
			<div class="flex flex-col gap-2">
				<a href={resolve(withNext('/login'))} class={buttonVariants()}>{m.org_accept_login()}</a>
				<div class="flex flex-col gap-2 sm:flex-row">
					<a
						href={resolve(withNext('/register', 'employer'))}
						class={buttonVariants({ variant: 'outline' }) + ' flex-1'}
					>
						{m.org_accept_register_employer()}
					</a>
					<a
						href={resolve(withNext('/register', 'campus'))}
						class={buttonVariants({ variant: 'outline' }) + ' flex-1'}
					>
						{m.org_accept_register_campus()}
					</a>
				</div>
			</div>
		{:else if role}
			<div class="flex flex-col gap-1" data-testid="invite-role" data-role={role}>
				<p class="flex items-center gap-2 text-body-md text-on-surface">
					<UserRoundIcon class="size-5 shrink-0 text-on-surface-variant" aria-hidden="true" />
					{m.org_accept_as({ role: ROLE_LABEL[role]() })}
				</p>
				{#if role === 'employer'}
					<p class="text-body-sm text-on-surface-variant">{m.org_accept_fits_employer()}</p>
				{:else if role === 'campus'}
					<p class="text-body-sm text-on-surface-variant">{m.org_accept_fits_campus()}</p>
				{/if}
			</div>
			{#if canJoin}
				<FormAlert message={error} />
				<Button disabled={accept.isPending} onclick={join}>
					{accept.isPending ? m.org_accepting() : m.org_accept_action()}
				</Button>
			{:else}
				<FormAlert tone="info" message={m.org_accept_wrong_role()} />
				<Button variant="outline" disabled={leaving} onclick={logout}>
					{leaving ? m.org_accept_logging_out() : m.org_accept_logout()}
				</Button>
			{/if}
		{/if}
	{/if}
</AuthCard>
