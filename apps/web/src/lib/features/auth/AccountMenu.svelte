<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import CircleUserIcon from '@lucide/svelte/icons/circle-user';
	import { useQueryClient } from '@tanstack/svelte-query';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
	import { homeFor } from './next';

	const queryClient = useQueryClient();
	let busy = $state(false);

	async function logout() {
		busy = true;
		await session.logout();
		// Nothing cached for the previous account may leak into the next one.
		queryClient.clear();
		busy = false;
		await goto(resolve(localized('/login')));
	}
</script>

{#if session.status === 'authenticated' && session.user && session.role}
	<DropdownMenu.Root>
		<DropdownMenu.Trigger>
			{#snippet child({ props })}
				<Button {...props} variant="ghost" size="icon" aria-label={m.shell_account_menu()}>
					<CircleUserIcon class="size-5" aria-hidden="true" />
				</Button>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content align="end" class="w-56">
			<DropdownMenu.Label class="truncate font-normal text-muted-foreground">
				{session.user.email}
			</DropdownMenu.Label>
			<DropdownMenu.Separator />
			<DropdownMenu.Item onSelect={() => goto(resolve(localized(homeFor(session.role!))))}>
				{m.shell_nav_dashboard()}
			</DropdownMenu.Item>
			{#if session.role === 'seeker'}
				<DropdownMenu.Item onSelect={() => goto(resolve(localized('/seeker/profile')))}>
					{m.profile_nav_profile()}
				</DropdownMenu.Item>
				<DropdownMenu.Item onSelect={() => goto(resolve(localized('/seeker/applications')))}>
					{m.apps_nav_my()}
				</DropdownMenu.Item>
				<DropdownMenu.Item onSelect={() => goto(resolve(localized('/seeker/saved')))}>
					{m.saved_nav_jobs()}
				</DropdownMenu.Item>
				<DropdownMenu.Item onSelect={() => goto(resolve(localized('/seeker/saved/searches')))}>
					{m.saved_nav_searches()}
				</DropdownMenu.Item>
				<DropdownMenu.Item onSelect={() => goto(resolve(localized('/seeker/campus')))}>
					{m.campus_nav_affiliation()}
				</DropdownMenu.Item>
			{/if}
			{#if session.role === 'employer' || session.role === 'campus'}
				<DropdownMenu.Item
					onSelect={() => goto(resolve(localized(`/${session.role}/organization`)))}
				>
					{m.org_nav_organization()}
				</DropdownMenu.Item>
			{/if}
			{#if session.role === 'employer'}
				<DropdownMenu.Item onSelect={() => goto(resolve(localized('/employer/jobs')))}>
					{m.jobs_nav()}
				</DropdownMenu.Item>
				<DropdownMenu.Item onSelect={() => goto(resolve(localized('/employer/analytics')))}>
					{m.analytics_nav()}
				</DropdownMenu.Item>
				<DropdownMenu.Item onSelect={() => goto(resolve(localized('/employer/talent')))}>
					{m.talent_nav()}
				</DropdownMenu.Item>
				<DropdownMenu.Item onSelect={() => goto(resolve(localized('/employer/billing')))}>
					{m.billing_nav()}
				</DropdownMenu.Item>
			{/if}
			{#if session.role === 'campus'}
				<DropdownMenu.Item onSelect={() => goto(resolve(localized('/campus/students')))}>
					{m.campus_nav_students()}
				</DropdownMenu.Item>
				<DropdownMenu.Item onSelect={() => goto(resolve(localized('/campus/jobs')))}>
					{m.jobs_nav()}
				</DropdownMenu.Item>
			{/if}
			<DropdownMenu.Item onSelect={() => goto(resolve(localized('/account')))}>
				{m.shell_nav_account()}
			</DropdownMenu.Item>
			<DropdownMenu.Separator />
			<DropdownMenu.Item disabled={busy} onSelect={logout}>{m.shell_nav_logout()}</DropdownMenu.Item
			>
		</DropdownMenu.Content>
	</DropdownMenu.Root>
{:else}
	<a
		href={resolve(localized('/register'))}
		class={buttonVariants({ size: 'sm', variant: 'ghost' })}
	>
		{m.shell_nav_register()}
	</a>
	<a href={resolve(localized('/login'))} class={buttonVariants({ size: 'sm' })}>
		{m.shell_nav_login()}
	</a>
{/if}
