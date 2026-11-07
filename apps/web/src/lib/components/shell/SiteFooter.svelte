<script lang="ts">
	import { resolve } from '$app/paths';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	const year = new Date().getFullYear();
	const product = [
		{ path: '/about', label: m.shell_nav_about },
		{ path: '/pricing', label: m.shell_nav_pricing },
		{ path: '/help', label: m.shell_nav_help }
	];
	const legal = [
		{ path: '/legal/terms', label: m.shell_footer_terms },
		{ path: '/legal/privacy', label: m.shell_footer_privacy }
	];
</script>

{#snippet column(title: string, items: typeof product)}
	<nav aria-label={title} class="flex flex-col gap-2">
		<h2 class="font-semibold">{title}</h2>
		{#each items as item (item.path)}
			<a class="text-muted-foreground hover:text-foreground" href={resolve(localized(item.path))}>
				{item.label()}
			</a>
		{/each}
	</nav>
{/snippet}

<footer class="mt-16 border-t">
	<div class="mx-auto grid max-w-6xl gap-8 px-4 py-10 text-sm sm:grid-cols-3">
		<div class="flex flex-col gap-2">
			<span class="text-lg font-extrabold text-primary">FINDME</span>
			<p class="text-muted-foreground">{m.shell_footer_tagline()}</p>
		</div>
		{@render column(m.shell_footer_product(), product)}
		{@render column(m.shell_footer_legal(), legal)}
	</div>
	<p class="border-t py-4 text-center text-xs text-muted-foreground">
		{m.shell_footer_copyright({ year })}
	</p>
</footer>
