<script lang="ts">
	import { page } from '$app/state';
	import { baseLocale, getLocale, locales, localizeHref } from '#lib/paraglide/runtime.js';

	/** Title, description, canonical, hreflang, Open Graph and Twitter tags (NFR-805). */
	let { title, description, path }: { title: string; description: string; path: string } = $props();

	const ogLocale = { id: 'id_ID', en: 'en_US' } as const;
	const locale = getLocale();
	const absolute = (href: string) => new URL(href, page.url.origin).href;
	const canonical = $derived(absolute(localizeHref(path, { locale })));
</script>

<svelte:head>
	<title>{title}</title>
	<meta name="description" content={description} />
	<link rel="canonical" href={canonical} />
	{#each locales as alt (alt)}
		<link rel="alternate" hreflang={alt} href={absolute(localizeHref(path, { locale: alt }))} />
	{/each}
	<link
		rel="alternate"
		hreflang="x-default"
		href={absolute(localizeHref(path, { locale: baseLocale }))}
	/>
	<meta property="og:type" content="website" />
	<meta property="og:site_name" content="FINDME" />
	<meta property="og:title" content={title} />
	<meta property="og:description" content={description} />
	<meta property="og:url" content={canonical} />
	<meta property="og:locale" content={ogLocale[locale]} />
	<meta name="twitter:card" content="summary" />
	<meta name="twitter:title" content={title} />
	<meta name="twitter:description" content={description} />
</svelte:head>
