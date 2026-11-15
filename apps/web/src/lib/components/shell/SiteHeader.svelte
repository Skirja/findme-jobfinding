<script lang="ts">
	import { resolve } from '$app/paths';
	import AccountMenu from '#lib/features/auth/AccountMenu.svelte';
	import MessagesLink from '#lib/features/chat/MessagesLink.svelte';
	import NotificationBell from '#lib/features/notifications/NotificationBell.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import LanguageSwitcher from './LanguageSwitcher.svelte';
	import ThemeToggle from './ThemeToggle.svelte';

	const links = [
		{ path: '/jobs', label: m.shell_nav_jobs },
		{ path: '/blog', label: m.shell_nav_blog },
		{ path: '/about', label: m.shell_nav_about },
		{ path: '/pricing', label: m.shell_nav_pricing },
		{ path: '/help', label: m.shell_nav_help }
	];
</script>

<header class="sticky top-0 z-40 border-b bg-background/90 backdrop-blur">
	<div class="mx-auto flex max-w-6xl flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3">
		<a
			href={resolve(localized('/'))}
			aria-label={m.shell_home_label()}
			class="text-xl font-extrabold tracking-tight text-primary"
		>
			FINDME
		</a>
		<nav aria-label={m.shell_nav_main()} class="order-last w-full sm:order-none sm:w-auto">
			<ul class="flex gap-4 text-sm font-medium">
				{#each links as link (link.path)}
					<li>
						<a
							href={resolve(localized(link.path))}
							class="text-muted-foreground transition-colors hover:text-foreground"
						>
							{link.label()}
						</a>
					</li>
				{/each}
			</ul>
		</nav>
		<div class="ml-auto flex items-center gap-2">
			<LanguageSwitcher />
			<ThemeToggle />
			<MessagesLink />
			<NotificationBell />
			<AccountMenu />
		</div>
	</div>
</header>
