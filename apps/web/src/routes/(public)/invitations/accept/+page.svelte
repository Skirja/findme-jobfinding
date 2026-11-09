<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import type { Path } from '$app/types';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { Loading } from '#lib/components/state/index.js';
	import AuthCard from '#lib/features/auth/AuthCard.svelte';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { orgErrorMessage } from '#lib/features/organization/errors.js';
	import { createAcceptInvitation } from '#lib/features/organization/queries.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
	import { toast } from 'svelte-sonner';

	/**
	 * The link of a member invitation email (FR-226). Holding the token proves the address;
	 * the visitor logs in or signs up first (coming back here through `next`), then accepts.
	 */
	const token = $derived(page.url.searchParams.get('token') ?? '');
	const accept = createAcceptInvitation();
	let error = $state<string | null>(null);

	const here = $derived(encodeURIComponent(page.url.pathname + page.url.search));
	// Login and register come back here through `next` (validated by safeNext there).
	const withNext = (path: string) => `${localized(path)}?next=${here}` as Path;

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
</script>

<AuthCard title={m.org_accept_title()} description={m.org_accept_body()}>
	{#if token === ''}
		<FormAlert message={m.org_accept_missing_token()} />
	{:else if session.status === 'loading'}
		<Loading rows={1} />
	{:else if session.status === 'anonymous'}
		<p class="text-sm text-muted-foreground">{m.org_accept_signed_out()}</p>
		<div class="flex flex-wrap gap-2">
			<a href={resolve(withNext('/login'))} class={buttonVariants()}>{m.org_accept_login()}</a>
			<a href={resolve(withNext('/register'))} class={buttonVariants({ variant: 'outline' })}>
				{m.org_accept_register()}
			</a>
		</div>
	{:else}
		<FormAlert message={error} />
		<Button disabled={accept.isPending} onclick={join}>
			{accept.isPending ? m.org_accepting() : m.org_accept_action()}
		</Button>
	{/if}
</AuthCard>
