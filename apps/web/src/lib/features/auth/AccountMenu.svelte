<script lang="ts" module>
	/** `ra•••@example.com`: enough to recognise the account without showing the whole address. */
	export function maskEmail(email: string): string {
		const at = email.lastIndexOf('@');
		if (at < 1) return '•••';
		const local = email.slice(0, at);
		const keep = local.length > 3 ? 2 : 1;
		return `${local.slice(0, keep)}•••${email.slice(at)}`;
	}
</script>

<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import CircleUserIcon from '@lucide/svelte/icons/circle-user';
	import { useQueryClient } from '@tanstack/svelte-query';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session, type Role } from '#lib/session.svelte.js';
	import { homeFor } from './next';

	const queryClient = useQueryClient();
	let busy = $state(false);

	const roleLabel: Record<Role, () => string> = {
		seeker: m.auth_role_seeker,
		employer: m.auth_role_employer,
		campus: m.auth_role_campus,
		admin: m.admin_role_admin
	};

	/** The links of the trimmed menu (H-01): the role navigation lives in the rail and bar. */
	const links = $derived.by(() => {
		const role = session.role;
		if (!role) return [];
		// The seeker area has its own settings page; every other role's settings are the
		// notification preferences every role shares.
		const settings = role === 'seeker' ? '/seeker/settings' : '/notifications/preferences';
		return [
			{ path: homeFor(role), label: m.shell_nav_dashboard },
			{ path: '/account', label: m.shell_nav_account },
			{ path: settings, label: m.shell_account_settings }
		];
	});

	async function logout() {
		busy = true;
		await session.logout();
		// Nothing cached for the previous account may leak into the next one.
		queryClient.clear();
		busy = false;
		await goto(resolve(localized('/login')));
	}
</script>

{#if session.status === 'loading'}
	<!-- Fixed-width neutral placeholder until the bootstrap ends: no "Daftar/Masuk" flash. -->
	<span
		data-account-skeleton
		aria-hidden="true"
		class="block h-10 w-[5.75rem] animate-pulse rounded-shape-full bg-surface-container-high motion-reduce:animate-none max-sm:h-11 min-[400px]:w-[9.25rem]"
	></span>
{:else if session.status === 'authenticated' && session.user && session.role}
	<DropdownMenu.Root>
		<DropdownMenu.Trigger>
			{#snippet child({ props })}
				<IconButton {...props} label={m.shell_account_menu()}>
					<CircleUserIcon class="size-5" aria-hidden="true" />
				</IconButton>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content align="end" class="w-64">
			<DropdownMenu.Label class="flex flex-col gap-0.5">
				<span class="text-title-sm text-on-surface">{roleLabel[session.role]()}</span>
				<span class="truncate text-body-sm text-on-surface-variant">
					{maskEmail(session.user.email)}
				</span>
			</DropdownMenu.Label>
			<DropdownMenu.Separator />
			{#each links as link (link.path)}
				<DropdownMenu.Item>
					{#snippet child({ props })}
						<a {...props} href={resolve(localized(link.path))}>{link.label()}</a>
					{/snippet}
				</DropdownMenu.Item>
			{/each}
			<DropdownMenu.Separator />
			<DropdownMenu.Item disabled={busy} onSelect={logout}>{m.shell_nav_logout()}</DropdownMenu.Item
			>
		</DropdownMenu.Content>
	</DropdownMenu.Root>
{:else}
	<a
		href={resolve(localized('/register'))}
		class={[buttonVariants({ size: 'sm', variant: 'ghost' }), 'max-[399px]:hidden']}
	>
		{m.shell_nav_register()}
	</a>
	<a href={resolve(localized('/login'))} class={buttonVariants({ size: 'sm' })}>
		{m.shell_nav_login()}
	</a>
{/if}
