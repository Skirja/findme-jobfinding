<script lang="ts">
	import type { Attachment } from 'svelte/attachments';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import AccountMenu from '#lib/features/auth/AccountMenu.svelte';
	import MessagesLink from '#lib/features/chat/MessagesLink.svelte';
	import NotificationBell from '#lib/features/notifications/NotificationBell.svelte';
	import { isCurrent, localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import LanguageSwitcher from './LanguageSwitcher.svelte';
	import ThemeToggle from './ThemeToggle.svelte';

	/**
	 * The top app bar (design doc §B.2, ADR-0037 decision 4): one 64 px row from 320 px with the
	 * logo and the actions. `publicNav` adds the public "Main" navigation: inline from `lg`, and
	 * on narrower screens one horizontally scrolling row under the bar (never a sheet, §Z P0-2).
	 * It is one element placed by grid areas, so the DOM order stays logo → "Main" → actions.
	 */
	let {
		publicNav = false,
		measure
	}: {
		publicNav?: boolean;
		/** Attached to the <header>, so the shell can track its height (`--header-h`). */
		measure?: Attachment<HTMLElement>;
	} = $props();

	const links = [
		{ path: '/jobs', label: m.shell_nav_jobs },
		{ path: '/blog', label: m.shell_nav_blog },
		{ path: '/about', label: m.shell_nav_about },
		{ path: '/pricing', label: m.shell_nav_pricing },
		{ path: '/help', label: m.shell_nav_help }
	];

	// Solid `surface` at the top, `surface-container` + e2 once the page has scrolled: a 1 px
	// sentinel at the top of the document leaves the viewport as soon as the page moves.
	let scrolled = $state(false);

	const watchTop: Attachment<HTMLElement> = (sentinel) => {
		const observer = new IntersectionObserver(([entry]) => {
			scrolled = !entry.isIntersecting;
		});
		observer.observe(sentinel);
		return () => observer.disconnect();
	};
</script>

<div
	{@attach watchTop}
	aria-hidden="true"
	class="pointer-events-none absolute top-0 h-px w-px"
></div>

<header
	{@attach measure}
	data-scrolled={scrolled ? 'true' : 'false'}
	class={[
		'sticky top-0 z-40 transition-[background-color,box-shadow] duration-(--dur-effects-default) ease-effects [view-transition-name:app-header]',
		scrolled ? 'bg-surface-container shadow-e2' : 'bg-surface'
	]}
>
	<div
		class={[
			'grid grid-cols-[auto_minmax(0,1fr)] items-center gap-x-2 px-4 md:px-6',
			// The public frame centres its content column; the role frame spans the window like
			// the rail under it, so the logo sits over the rail and the actions reach the edge.
			publicNav && 'mx-auto max-w-6xl lg:grid-cols-[auto_minmax(0,1fr)_auto]'
		]}
	>
		<a
			href={resolve(localized('/'))}
			aria-label={m.shell_home_label()}
			class="col-start-1 row-start-1 flex h-16 items-center rounded-shape-sm text-title-lg font-extrabold tracking-tight text-primary"
		>
			FINDME
		</a>
		{#if publicNav}
			<nav
				aria-label={m.shell_nav_main()}
				class="col-span-2 row-start-2 -mx-4 min-w-0 md:-mx-6 lg:col-span-1 lg:col-start-2 lg:row-start-1 lg:mx-0"
			>
				<ul
					class="flex [scrollbar-width:none] gap-1 overflow-x-auto px-4 pt-1 pb-2 md:px-6 lg:justify-center lg:overflow-visible lg:p-0"
				>
					{#each links as link (link.path)}
						<li>
							<a
								href={resolve(localized(link.path))}
								aria-current={isCurrent(page.url.pathname, link.path) ? 'page' : undefined}
								class="state-layer inline-flex h-10 items-center rounded-shape-full px-3 text-label-lg whitespace-nowrap text-on-surface-variant aria-[current=page]:bg-secondary-container aria-[current=page]:font-bold aria-[current=page]:text-on-secondary-container max-sm:min-h-11"
							>
								{link.label()}
							</a>
						</li>
					{/each}
				</ul>
			</nav>
		{/if}
		<div
			class={[
				'col-start-2 row-start-1 flex h-16 items-center justify-end gap-1 sm:gap-2',
				publicNav && 'lg:col-start-3'
			]}
		>
			<LanguageSwitcher />
			<ThemeToggle />
			<!--
				The account box keeps the width of its widest state (signed in, or "Daftar" and
				"Masuk"), so nothing to its left moves when the session bootstrap ends.
			-->
			<div
				data-account-box
				class="flex min-w-[5.75rem] items-center justify-end gap-1 min-[400px]:min-w-[9.25rem] sm:gap-2"
			>
				<!-- On compact the messages live in the bottom bar (role frame) or behind the dashboard. -->
				<div class="contents max-sm:hidden"><MessagesLink /></div>
				<NotificationBell />
				<AccountMenu />
			</div>
		</div>
	</div>
</header>
