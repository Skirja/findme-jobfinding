<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Attachment } from 'svelte/attachments';
	import { MediaQuery } from 'svelte/reactivity';
	import { page } from '$app/state';
	import { claimedByRole, fabFor, roleArea } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
	import Fab from './Fab.svelte';
	import NavBar from './NavBar.svelte';
	import NavRail from './NavRail.svelte';
	import SiteFooter from './SiteFooter.svelte';
	import TopAppBar from './TopAppBar.svelte';
	import { hideSplash } from './splash';

	/**
	 * The adaptive app shell (UI-26, ADR-0037 decisions 1–4, design doc §B.2 with §Z). The public
	 * frame is the top app bar with the "Main" navigation, one main and the footer; the role
	 * frame (a signed-in user inside their area, `roleArea()`) is the top app bar, the rail from
	 * 768 px or the bottom bar and FAB below it, and one main. DOM order: skip link → header →
	 * rail or bar → main → footer; the page content is rendered once in either frame.
	 */
	let { children }: { children: Snippet } = $props();

	const wide = new MediaQuery('min-width: 768px');

	// The prerendered marketing pages always use the public frame (they render before the session).
	const marketing = $derived(page.route.id?.startsWith('/(marketing)') ?? false);
	const role = $derived(session.status === 'authenticated' ? session.role : null);
	// A public page that a role's navigation also links to (`/jobs` for a seeker) gets the role
	// frame or the public one depending on the session. On a browser that had a signed-in session
	// (the session hint), the frame is held (header and an empty main) behind the splash until
	// the bootstrap has decided, so it never flips in view. Without the hint, guests and crawlers
	// get the public frame at once instead of waiting for `/auth/refresh` and `/auth/me` (ADR-0037
	// decision 1, NFR-107). Role areas wait in their guards; other pages render at once.
	const held = $derived(
		!marketing && session.status === 'loading' && session.hinted && claimedByRole(page.url.pathname)
	);
	const frameRole = $derived(
		!held && !marketing && role !== null && roleArea(page.url.pathname, role) ? role : null
	);
	const compactRole = $derived(frameRole !== null && !wide.current);
	const hasFab = $derived(frameRole !== null && fabFor(frameRole) !== null);

	/**
	 * An attachment that keeps the layout token `name` equal to the live height of the element,
	 * or of its first `<nav>` when `within` is set (the bottom bar inside its host).
	 */
	function heightToken(name: string, within = false): Attachment<HTMLElement> {
		return (node) => {
			const el = within ? node.querySelector('nav') : node;
			if (!el) return;
			const root = document.documentElement;
			const write = () => root.style.setProperty(name, `${el.getBoundingClientRect().height}px`);
			write();
			const observer = new ResizeObserver(write);
			observer.observe(el);
			return () => {
				observer.disconnect();
				root.style.setProperty(name, '0px');
			};
		};
	}

	// --header-h and --bottom-bar-h drive every sticky offset, the scroll padding and the main
	// padding (layout.css defaults both to 64 px until the shell measures them).
	const measureHeader = heightToken('--header-h');
	const measureBottomBar = heightToken('--bottom-bar-h', true);
	// Attached to <main> while the frame has no bottom bar: nothing to clear at the bottom.
	const noBottomBar: Attachment<HTMLElement> = () => {
		document.documentElement.style.setProperty('--bottom-bar-h', '0px');
	};

	// The cold-load splash (app.html) leaves once the frame is decided.
	$effect(() => {
		if (!held) hideSplash();
	});
</script>

<div class="flex min-h-dvh flex-col">
	<a
		href="#main"
		class="sr-only rounded-shape-full bg-primary px-4 py-2 text-label-lg text-primary-foreground focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:z-50"
	>
		{m.shell_skip_to_content()}
	</a>
	<TopAppBar measure={measureHeader} publicNav={!held && frameRole === null} />
	{#if held}
		<main {@attach noBottomBar} id="main" class="mx-auto w-full max-w-6xl min-w-0 flex-1"></main>
	{:else}
		<div
			class={[
				'flex flex-1 flex-col',
				frameRole !== null && 'md:grid md:grid-cols-[auto_minmax(0,1fr)] md:items-start'
			]}
		>
			{#if frameRole !== null}
				{#if wide.current}
					<NavRail role={frameRole} />
				{:else}
					<div {@attach measureBottomBar} class="contents">
						<NavBar role={frameRole} />
					</div>
					<Fab role={frameRole} />
				{/if}
			{/if}
			<main
				{@attach !compactRole && noBottomBar}
				id="main"
				class={[
					'mx-auto w-full max-w-6xl min-w-0 flex-1 px-4',
					frameRole === null ? 'py-10' : 'py-6 md:px-6 lg:px-8',
					compactRole &&
						(hasFab
							? 'pb-[calc(var(--bottom-bar-h)+5.5rem)]'
							: 'pb-[calc(var(--bottom-bar-h)+1.5rem)]')
				]}
			>
				{@render children()}
			</main>
		</div>
		{#if frameRole === null}
			<SiteFooter />
		{/if}
	{/if}
</div>
