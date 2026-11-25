<script lang="ts">
	import EllipsisIcon from '@lucide/svelte/icons/ellipsis';
	import XIcon from '@lucide/svelte/icons/x';
	import { afterNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import * as Sheet from '#lib/components/ui/sheet/index.js';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import { isCurrent, type NavGroup } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import NavItemLink from './NavItemLink.svelte';

	/**
	 * "Lainnya" on the bottom bar: a bottom sheet with every group the bar has no room for. The
	 * button shows the current pill while the current page is one of them, and says so to
	 * assistive tech (no bar link carries aria-current then).
	 */
	let { groups }: { groups: NavGroup[] } = $props();

	let open = $state(false);
	const uid = $props.id();
	const active = $derived(
		groups.some((g) => g.items.some((i) => isCurrent(page.url.pathname, i.href)))
	);

	afterNavigate(() => {
		open = false;
	});
</script>

<Sheet.Root bind:open>
	<Sheet.Trigger
		data-active={active ? 'true' : undefined}
		class="group flex min-h-14 w-full min-w-0 flex-col items-center justify-center gap-1 rounded-shape-md py-1.5 text-label-md text-on-surface-variant data-[active=true]:text-on-surface"
	>
		<span
			class="state-layer relative flex h-8 w-14 items-center justify-center rounded-shape-full group-hover:[--state-layer-opacity:0.08] group-data-[active=true]:bg-secondary-container group-data-[active=true]:text-on-secondary-container"
		>
			<EllipsisIcon class="size-6" aria-hidden="true" />
		</span>
		<span class="max-w-full truncate px-0.5 max-[359px]:text-[11px] max-[359px]:tracking-normal"
			>{m.shell_nav_more()}</span
		>
		{#if active}
			<span class="sr-only">, {m.shell_nav_more_current()}</span>
		{/if}
	</Sheet.Trigger>
	<Sheet.Content side="bottom" class="gap-0" showCloseButton={false}>
		<Sheet.Header class="pr-14">
			<Sheet.Title>{m.shell_nav_more_title()}</Sheet.Title>
		</Sheet.Header>
		<div class="flex flex-col gap-1 overflow-y-auto overscroll-contain px-3 pb-4">
			{#each groups as group (group.id)}
				{@const labelId = `${uid}-${group.id}`}
				{#if group.label}
					<p id={labelId} class="px-4 pt-3 pb-1 text-title-sm text-on-surface-variant">
						{group.label()}
					</p>
				{/if}
				<ul aria-labelledby={group.label ? labelId : undefined} class="flex flex-col gap-1">
					{#each group.items as item (item.id)}
						<li>
							<NavItemLink {item} variant="sheet" onselect={() => (open = false)} />
						</li>
					{/each}
				</ul>
			{/each}
		</div>
		<!--
			The icon-only close button carries a tooltip like every icon button (ADR-0037). It comes
			last, as in the default sheet, so focus opens on the first link and Escape closes the sheet.
		-->
		<Tooltip.Provider>
			<Sheet.Close>
				{#snippet child({ props })}
					<IconButton {...props} label={m.common_close()} class="absolute top-3 right-3">
						<XIcon aria-hidden="true" />
					</IconButton>
				{/snippet}
			</Sheet.Close>
		</Tooltip.Provider>
	</Sheet.Content>
</Sheet.Root>
