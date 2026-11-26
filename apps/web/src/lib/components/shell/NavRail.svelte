<script lang="ts">
	import PanelLeftCloseIcon from '@lucide/svelte/icons/panel-left-close';
	import PanelLeftOpenIcon from '@lucide/svelte/icons/panel-left-open';
	import { MediaQuery } from 'svelte/reactivity';
	import { resolve } from '$app/paths';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import {
		fabFor,
		loadRailPreference,
		localized,
		navFor,
		saveRailPreference,
		type RailPreference,
		type Role
	} from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import FabMenu from './FabMenu.svelte';
	import NavItemLink from './NavItemLink.svelte';

	/**
	 * The navigation rail of a role (design §B.1/§B.2): from md a collapsed 88px rail with
	 * labels, from lg a 264px rail that the viewer can collapse. The choice is kept in
	 * localStorage; without one the rail is expanded from 1280px and collapsed below. A FAB with
	 * more quick actions (employer, design doc §Z "FAB menu") gets its menu button right after
	 * it: beside the extended FAB, under the collapsed one.
	 */
	let { role }: { role: Role } = $props();

	const medium = new MediaQuery('min-width: 768px');
	const expandedWindow = new MediaQuery('min-width: 1024px');
	const large = new MediaQuery('min-width: 1280px');

	let preference = $state<RailPreference | null>(loadRailPreference());
	const expanded = $derived(
		expandedWindow.current && (preference ? preference === 'expanded' : large.current)
	);
	const groups = $derived(navFor(role));
	const fab = $derived(fabFor(role));
	const uid = $props.id();

	function toggle() {
		preference = expanded ? 'collapsed' : 'expanded';
		saveRailPreference(preference);
	}

	const toggleLabel = $derived(expanded ? m.shell_nav_collapse() : m.shell_nav_expand());
</script>

{#if medium.current}
	<Tooltip.Provider>
		<nav
			aria-label={m.shell_nav_role()}
			data-testid="nav-rail"
			data-expanded={expanded ? 'true' : 'false'}
			class={[
				'sticky top-(--header-h) flex h-[calc(100dvh-var(--header-h))] shrink-0 flex-col gap-1 overflow-y-auto overscroll-contain bg-surface-container-low pt-3 pb-6 [view-transition-name:app-nav]',
				expanded ? 'w-[264px] px-3' : 'w-[88px] px-2'
			]}
		>
			{#if expandedWindow.current}
				<div class={['flex h-12 items-center', expanded ? 'px-1' : 'justify-center']}>
					<Tooltip.Root>
						<Tooltip.Trigger>
							{#snippet child({ props })}
								<Button
									{...props}
									variant="ghost"
									size="icon"
									data-testid="nav-rail-toggle"
									aria-label={toggleLabel}
									aria-expanded={expanded}
									class="aria-expanded:bg-transparent aria-expanded:text-on-surface-variant"
									onclick={toggle}
								>
									{#if expanded}
										<PanelLeftCloseIcon class="size-6" aria-hidden="true" />
									{:else}
										<PanelLeftOpenIcon class="size-6" aria-hidden="true" />
									{/if}
								</Button>
							{/snippet}
						</Tooltip.Trigger>
						<Tooltip.Content side="right">{toggleLabel}</Tooltip.Content>
					</Tooltip.Root>
				</div>
			{/if}

			{#if fab}
				{@const FabIcon = fab.icon}
				<div
					class={[
						'mb-2 flex',
						expanded ? 'items-center gap-2 px-1' : 'flex-col items-center gap-2'
					]}
				>
					{#if expanded}
						<a
							href={resolve(localized(fab.href))}
							data-testid="nav-fab"
							class="state-layer flex h-14 min-w-0 flex-1 items-center gap-3 rounded-shape-lg bg-primary-container px-4 text-label-lg text-on-primary-container"
						>
							<FabIcon class="size-6 shrink-0" aria-hidden="true" />
							<span>{fab.label()}</span>
						</a>
					{:else}
						<Tooltip.Root>
							<Tooltip.Trigger>
								{#snippet child({ props })}
									<a
										{...props}
										href={resolve(localized(fab.href))}
										data-testid="nav-fab"
										aria-label={fab.label()}
										class="state-layer flex size-14 items-center justify-center rounded-shape-lg bg-primary-container text-on-primary-container"
									>
										<FabIcon class="size-6" aria-hidden="true" />
									</a>
								{/snippet}
							</Tooltip.Trigger>
							<Tooltip.Content side="right">{fab.label()}</Tooltip.Content>
						</Tooltip.Root>
					{/if}
					{#if fab.more?.length}
						<FabMenu actions={fab.more} side="right" align="start" class="shrink-0" />
					{/if}
				</div>
			{/if}

			{#each groups as group, i (group.id)}
				{@const labelId = `${uid}-${group.id}`}
				{#if !expanded && i > 0}
					<div class="mx-auto my-2 h-px w-10 shrink-0 bg-border" aria-hidden="true"></div>
				{/if}
				{#if group.label}
					<p
						id={labelId}
						class={expanded ? 'px-4 pt-3 pb-1 text-title-sm text-on-surface-variant' : 'sr-only'}
					>
						{group.label()}
					</p>
				{/if}
				<ul aria-labelledby={group.label ? labelId : undefined} class="flex flex-col gap-1">
					{#each group.items as item (item.id)}
						<li>
							<NavItemLink {item} variant={expanded ? 'rail' : 'compact'} tooltip={!expanded} />
						</li>
					{/each}
				</ul>
			{/each}
		</nav>
	</Tooltip.Provider>
{/if}
