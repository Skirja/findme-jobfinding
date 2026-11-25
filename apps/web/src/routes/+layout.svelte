<script lang="ts">
	import './layout.css';
	import { onMount } from 'svelte';
	import { QueryClientProvider } from '@tanstack/svelte-query';
	import { ModeWatcher } from 'mode-watcher';
	import favicon from '#lib/assets/favicon.svg';
	import { accountCacheGuard, forgetAccount } from '#lib/api/account-cache.js';
	import { createQueryClient, refetchGuestReads } from '#lib/api/query.js';
	import { Toaster } from '#lib/components/ui/sonner/index.js';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import AppShell from '#lib/components/shell/AppShell.svelte';
	import NavProgress from '#lib/components/shell/NavProgress.svelte';
	import UnsavedDialog from '#lib/components/shell/UnsavedDialog.svelte';
	import { setupViewTransitions } from '#lib/components/shell/view-transitions.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { session } from '#lib/session.svelte.js';
	import { flushOnNavigate } from '#lib/unsaved.svelte.js';
	import { applyProfileLanguage } from '#lib/features/profile/language.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	const queryClient = createQueryClient();

	// Page transitions (UI-19) and the undo commit before leaving a page (TDD §7.9): once.
	setupViewTransitions();
	flushOnNavigate();

	// Cached data belongs to one account: drop it when the account changes or signs out.
	const accountSeen = accountCacheGuard({
		clear: () => forgetAccount(queryClient, session.status === 'authenticated')
	});
	$effect(() => {
		if (session.status === 'loading') return;
		accountSeen(session.status === 'authenticated' ? (session.user?.id ?? null) : null);
	});
	// Public reads may go out as a guest during the bootstrap (TDD §7.4). If it then finds a
	// session, their results lack the user's view (`is_saved`): refetch them with the token,
	// including the ones still in flight.
	$effect(() => session.onGuestReadsStale(() => void refetchGuestReads(queryClient)));

	// FR-1202: after sign-in, adopt the profile's language once per user when the browser
	// has no explicit choice of its own.
	let languageSyncedFor: string | null = null;
	$effect(() => {
		const id = session.status === 'authenticated' ? (session.user?.id ?? null) : null;
		if (id !== null && id !== languageSyncedFor) {
			languageSyncedFor = id;
			void applyProfileLanguage(queryClient);
		}
	});

	onMount(() => {
		// The static app.html says lang="id"; correct it for /en pages once the app runs.
		document.documentElement.lang = getLocale();
		void session.bootstrap();
	});
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<!-- The theme script lives in static/theme-init.js: the CSP blocks inline scripts. -->
<ModeWatcher disableHeadScriptInjection />
<Toaster />

<QueryClientProvider client={queryClient}>
	<Tooltip.Provider>
		<AppShell>
			{@render children()}
		</AppShell>
		<NavProgress />
		<UnsavedDialog />
	</Tooltip.Provider>
</QueryClientProvider>
