<script lang="ts">
	import { page } from '$app/state';
	import { baseLocale, getLocale, locales, localizeHref } from '#lib/paraglide/runtime.js';
	import { articleDescription, articleJsonLd, articleTitle } from './jsonld';
	import type { BlogPost } from './types';

	/**
	 * The SEO tags of a public article (FR-1002, ADR-0031 §6, NFR-805): title, description,
	 * canonical and hreflang links, Open Graph `article` tags and the `Article` JSON-LD.
	 */
	let { post }: { post: BlogPost } = $props();

	const ogLocale = { id: 'id_ID', en: 'en_US' } as const;
	const locale = getLocale();
	const absolute = (href: string) => new URL(href, page.url.origin).href;
	const path = $derived(`/blog/${post.slug}`);
	const canonical = $derived(absolute(localizeHref(path, { locale })));
	const title = $derived(`${articleTitle(post)} | FINDME`);
	const description = $derived(articleDescription(post));
	const jsonLd = $derived(articleJsonLd(post, canonical, page.url.origin));

	// The JSON-LD script is created with textContent (never parsed as HTML) and removed on leave.
	$effect(() => {
		const script = document.createElement('script');
		script.type = 'application/ld+json';
		script.textContent = jsonLd;
		document.head.append(script);
		return () => script.remove();
	});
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
	<meta property="og:type" content="article" />
	<meta property="og:site_name" content="FINDME" />
	<meta property="og:title" content={title} />
	<meta property="og:description" content={description} />
	<meta property="og:url" content={canonical} />
	<meta property="og:locale" content={ogLocale[locale]} />
	<meta property="article:published_time" content={post.published_at} />
	<meta property="article:modified_time" content={post.updated_at} />
	{#if post.og_image}
		<meta property="og:image" content={post.og_image} />
	{/if}
	<meta name="twitter:card" content={post.og_image ? 'summary_large_image' : 'summary'} />
	<meta name="twitter:title" content={title} />
	<meta name="twitter:description" content={description} />
</svelte:head>
