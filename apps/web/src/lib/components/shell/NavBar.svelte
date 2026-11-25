<script lang="ts">
	import { MediaQuery } from 'svelte/reactivity';
	import { barItemsFor, moreGroupsFor, type Role } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import MoreSheet from './MoreSheet.svelte';
	import NavItemLink from './NavItemLink.svelte';

	/**
	 * The bottom navigation bar of a role in the compact window (below md, design §B.2): at most
	 * four items, then "Lainnya" with the rest in a bottom sheet. From md the rail takes over.
	 */
	let { role }: { role: Role } = $props();

	const medium = new MediaQuery('min-width: 768px');
	const items = $derived(barItemsFor(role));
	const rest = $derived(moreGroupsFor(role));
</script>

{#if !medium.current}
	<nav
		aria-label={m.shell_nav_bottom()}
		data-testid="nav-bar"
		class="fixed inset-x-0 bottom-0 z-40 bg-surface-container pb-[env(safe-area-inset-bottom)] shadow-e2 [view-transition-name:app-nav]"
	>
		<ul class="flex h-16 items-stretch px-1">
			{#each items as item (item.id)}
				<li class="flex min-w-0 flex-1">
					<NavItemLink {item} variant="compact" />
				</li>
			{/each}
			{#if rest.length > 0}
				<li class="flex min-w-0 flex-1">
					<MoreSheet groups={rest} />
				</li>
			{/if}
		</ul>
	</nav>
{/if}
