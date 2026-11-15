<script lang="ts">
	import './layout.css';
	import { onMount } from 'svelte';
	import { QueryClientProvider } from '@tanstack/svelte-query';
	import { ModeWatcher } from 'mode-watcher';
	import favicon from '#lib/assets/favicon.svg';
	import { accountCacheGuard, forgetAccount } from '#lib/api/account-cache.js';
	import { createQueryClient } from '#lib/api/query.js';
	import { Toaster } from '#lib/components/ui/sonner/index.js';
	import SiteFooter from '#lib/components/shell/SiteFooter.svelte';
	import SiteHeader from '#lib/components/shell/SiteHeader.svelte';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
	import { applyProfileLanguage } from '#lib/features/profile/language.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	const queryClient = createQueryClient();

	// Cached data belongs to one account: drop it when the account changes or signs out.
	const accountSeen = accountCacheGuard({
		clear: () => forgetAccount(queryClient, session.status === 'authenticated')
	});
	$effect(() => {
		if (session.status === 'loading') return;
		accountSeen(session.status === 'authenticated' ? (session.user?.id ?? null) : null);
	});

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

<ModeWatcher />
<Toaster />

<QueryClientProvider client={queryClient}>
	<div class="flex min-h-dvh flex-col">
		<a
			href="#main"
			class="sr-only rounded-md bg-primary px-4 py-2 text-primary-foreground focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:z-50 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
		>
			{m.shell_skip_to_content()}
		</a>
		<SiteHeader />
		<!-- min-h-dvh keeps the footer below the first viewport, so content that loads after
		     the skeleton never shifts it (CLS, NFR-807). -->
		<main id="main" class="mx-auto min-h-dvh w-full max-w-6xl flex-1 px-4 py-10">
			{@render children()}
		</main>
		<SiteFooter />
	</div>
</QueryClientProvider>
