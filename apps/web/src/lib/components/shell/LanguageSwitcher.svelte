<script lang="ts">
	import { browser } from '$app/env';
	import { resolve } from '$app/paths';
	import type { LocalizedPath } from '#lib/nav.js';
	import { page } from '$app/state';
	import {
		deLocalizeHref,
		getLocale,
		localizeHref,
		setLocale,
		type Locale
	} from '#lib/paraglide/runtime.js';
	import { rememberLocale } from '#lib/i18n.js';
	import { saveLanguagePreference } from '#lib/features/profile/language.js';
	import { m } from '#lib/paraglide/messages.js';
	import { confirmLeave } from '#lib/unsaved.svelte.js';

	const options: { locale: Locale; short: string; name: string }[] = [
		{ locale: 'id', short: 'ID', name: 'Bahasa Indonesia' },
		{ locale: 'en', short: 'EN', name: 'English' }
	];

	const current = getLocale();
	// Prerendered pages cannot read the query string, so it is added only in the browser.
	// It matters on SPA pages such as /reset-password?token=…, where the link must keep it.
	const basePath = $derived(deLocalizeHref(page.url.pathname) + (browser ? page.url.search : ''));

	/** While a switch is pending (guard dialog, profile save, reload), a second click is ignored. */
	let busy = $state(false);

	async function choose(event: MouseEvent, locale: Locale) {
		if (event.metaKey || event.ctrlKey || event.shiftKey || event.button !== 0) return;
		event.preventDefault();
		if (busy) return;
		busy = true;
		// The switch reloads the page: unsaved input asks first (TC-UX-206, ADR-0037 decision 8).
		if (!(await confirmLeave())) {
			busy = false;
			return;
		}
		// Remember the explicit choice for the next visit, store it in the profile when signed
		// in (FR-1202), then load the localized URL.
		rememberLocale(locale);
		await saveLanguagePreference(locale);
		setLocale(locale);
	}
</script>

<!--
	The current language is shown, not linked; the other one is a link (role link, TC-UI-1201).
	On compact only the link remains, as a chip. WCAG 2.5.3 Label in Name: the accessible name
	starts with the visible code and contains the language name, "ID · Bahasa Indonesia".
-->
<nav
	aria-label={m.shell_language_label()}
	class="flex items-center rounded-shape-full border border-outline-variant p-0.5 text-label-lg"
>
	{#each options as option (option.locale)}
		{#if option.locale === current}
			<span
				aria-current="true"
				class="inline-flex h-9 items-center rounded-shape-full bg-secondary-container px-3 text-on-secondary-container max-sm:hidden"
			>
				{option.short}<span class="sr-only"> · {option.name}</span>
			</span>
		{:else}
			<a
				href={resolve(localizeHref(basePath, { locale: option.locale }) as LocalizedPath)}
				hreflang={option.locale}
				lang={option.locale}
				data-locale-choice={option.locale}
				aria-disabled={busy ? 'true' : undefined}
				data-sveltekit-reload
				onclick={(event) => choose(event, option.locale)}
				class="state-layer inline-flex h-9 items-center justify-center rounded-shape-full px-3 text-on-surface-variant aria-disabled:opacity-60 max-sm:size-11 max-sm:px-0"
			>
				{option.short}<span class="sr-only"> · {option.name}</span>
			</a>
		{/if}
	{/each}
</nav>
