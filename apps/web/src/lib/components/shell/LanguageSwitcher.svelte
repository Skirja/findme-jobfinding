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

	const options: { locale: Locale; short: string; name: string }[] = [
		{ locale: 'id', short: 'ID', name: 'Bahasa Indonesia' },
		{ locale: 'en', short: 'EN', name: 'English' }
	];

	const current = getLocale();
	// Prerendered pages cannot read the query string, so it is added only in the browser.
	// It matters on SPA pages such as /reset-password?token=…, where the link must keep it.
	const basePath = $derived(deLocalizeHref(page.url.pathname) + (browser ? page.url.search : ''));

	async function choose(event: MouseEvent, locale: Locale) {
		if (event.metaKey || event.ctrlKey || event.shiftKey || event.button !== 0) return;
		event.preventDefault();
		// Remember the explicit choice for the next visit, store it in the profile when signed
		// in (FR-1202), then load the localized URL.
		rememberLocale(locale);
		await saveLanguagePreference(locale);
		setLocale(locale);
	}
</script>

<nav
	aria-label={m.shell_language_label()}
	class="flex items-center rounded-full border p-0.5 text-xs font-semibold"
>
	{#each options as option (option.locale)}
		<a
			href={resolve(localizeHref(basePath, { locale: option.locale }) as LocalizedPath)}
			hreflang={option.locale}
			lang={option.locale}
			data-locale-choice={option.locale}
			aria-current={option.locale === current ? 'true' : undefined}
			data-sveltekit-reload
			onclick={(event) => choose(event, option.locale)}
			class="rounded-full px-2.5 py-1 transition-colors hover:bg-muted aria-[current=true]:bg-primary aria-[current=true]:text-primary-foreground"
		>
			<!-- WCAG 2.5.3 Label in Name: the accessible name starts with the visible code. -->
			{option.short}<span class="sr-only">, {option.name}</span>
		</a>
	{/each}
</nav>
