<script lang="ts">
	import Meta from '#lib/components/seo/Meta.svelte';
	import { m } from '#lib/paraglide/messages.js';

	const values = [m.about_value_transparency, m.about_value_access, m.about_value_privacy];
</script>

<Meta title={m.about_meta_title()} description={m.about_meta_description()} path="/about" />

<article class="mx-auto flex max-w-3xl flex-col gap-6">
	<h1 class="text-4xl font-extrabold tracking-tight">{m.about_title()}</h1>
	<p class="text-lg text-muted-foreground">{m.about_lead()}</p>
	<section class="flex flex-col gap-2">
		<h2 class="text-2xl font-bold">{m.about_mission_title()}</h2>
		<p>{m.about_mission_body()}</p>
	</section>
	<section class="flex flex-col gap-2">
		<h2 class="text-2xl font-bold">{m.about_values_title()}</h2>
		<ul class="list-disc space-y-2 pl-6">
			{#each values as value (value)}
				<li>{value()}</li>
			{/each}
		</ul>
	</section>
</article>
