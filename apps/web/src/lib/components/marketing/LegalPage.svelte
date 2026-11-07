<script lang="ts">
	import Meta from '#lib/components/seo/Meta.svelte';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';

	type Section = { title: () => string; body: () => string };

	let {
		title,
		metaTitle,
		metaDescription,
		path,
		intro,
		updated,
		sections
	}: {
		title: string;
		metaTitle: string;
		metaDescription: string;
		path: string;
		intro: string;
		/** ISO date of the last revision. */
		updated: string;
		sections: Section[];
	} = $props();

	const updatedLabel = $derived(
		new Intl.DateTimeFormat(getLocale(), { dateStyle: 'long', timeZone: 'UTC' }).format(
			new Date(updated)
		)
	);
</script>

<Meta title={metaTitle} description={metaDescription} {path} />

<article class="mx-auto flex max-w-3xl flex-col gap-6">
	<header class="flex flex-col gap-2">
		<h1 class="text-4xl font-extrabold tracking-tight">{title}</h1>
		<p class="text-sm text-muted-foreground">
			{m.legal_updated({ date: updatedLabel })}
		</p>
	</header>
	<p class="text-lg">{intro}</p>
	{#each sections as section (section.title)}
		<section class="flex flex-col gap-2">
			<h2 class="text-xl font-bold">{section.title()}</h2>
			<p class="text-muted-foreground">{section.body()}</p>
		</section>
	{/each}
</article>
