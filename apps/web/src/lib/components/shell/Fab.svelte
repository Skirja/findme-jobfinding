<script lang="ts">
	import type { Attachment } from 'svelte/attachments';
	import { on } from 'svelte/events';
	import { MediaQuery, createSubscriber } from 'svelte/reactivity';
	import EllipsisVerticalIcon from '@lucide/svelte/icons/ellipsis-vertical';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import { fabFor, isCurrent, localized, type Role } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { keyboardOpen } from './keyboard';

	/**
	 * The floating action button of a role in the compact window (design §B.2): 56px, 16px above
	 * the bottom bar. From md the rail carries the action itself. It is hidden on its own target
	 * page and while the on-screen keyboard covers the bottom of the viewport. It sits in its
	 * own landmark, and while it shows, the scroll padding clears it (WCAG 2.4.11). A role with
	 * more quick actions (employer, design doc §Z "FAB menu") gets a smaller button left of the
	 * FAB, on the same row, that opens them as a menu of links; the FAB itself stays the primary
	 * action's link, one click away (NFR-308). Both are fixed, so the menu button comes first in
	 * the DOM, where it sits on screen: Tab follows the reading order (WCAG 2.4.3).
	 */
	let { role }: { role: Role } = $props();

	const medium = new MediaQuery('min-width: 768px');
	const fab = $derived(fabFor(role));
	// A visual viewport much shorter than the layout viewport means an on-screen keyboard.
	const viewportResized = createSubscriber((update) => {
		const viewport = window.visualViewport;
		return viewport ? on(viewport, 'resize', update) : undefined;
	});
	const keyboard = $derived.by(() => {
		viewportResized();
		const viewport = window.visualViewport;
		return viewport ? keyboardOpen(viewport, window.innerHeight) : false;
	});

	// FAB height (56 px) and its 16 px gap: added to the bottom scroll padding of layout.css.
	const clearFab: Attachment<HTMLElement> = () => {
		const root = document.documentElement;
		root.style.setProperty('--fab-clearance', '88px');
		return () => root.style.removeProperty('--fab-clearance');
	};

	const visible = $derived(
		fab !== null && !medium.current && !keyboard && !isCurrent(page.url.pathname, fab.href)
	);
</script>

{#if visible && fab}
	{@const Icon = fab.icon}
	<aside {@attach clearFab} aria-label={m.shell_nav_quick_action()}>
		<Tooltip.Provider>
			{#if fab.more?.length}
				<DropdownMenu.Root>
					<DropdownMenu.Trigger>
						{#snippet child({ props })}
							<IconButton
								{...props}
								label={m.shell_fab_more()}
								side="top"
								variant="tonal"
								size="icon-lg"
								data-testid="nav-fab-more"
								class="fixed right-[calc(max(1rem,env(safe-area-inset-right))+56px+12px)] bottom-[calc(var(--bottom-bar-h)+20px)] z-30 rounded-shape-md shadow-e3"
							>
								<EllipsisVerticalIcon aria-hidden="true" />
							</IconButton>
						{/snippet}
					</DropdownMenu.Trigger>
					<DropdownMenu.Content side="top" align="end" class="w-56">
						{#each fab.more as action (action.href)}
							{@const ActionIcon = action.icon}
							<DropdownMenu.Item>
								{#snippet child({ props })}
									<a {...props} href={resolve(localized(action.href))}>
										<ActionIcon aria-hidden="true" />
										{action.label()}
									</a>
								{/snippet}
							</DropdownMenu.Item>
						{/each}
					</DropdownMenu.Content>
				</DropdownMenu.Root>
			{/if}
			<Tooltip.Root>
				<Tooltip.Trigger>
					{#snippet child({ props })}
						<a
							{...props}
							href={resolve(localized(fab.href))}
							data-testid="nav-fab"
							aria-label={fab.label()}
							class="state-layer fixed right-[max(1rem,env(safe-area-inset-right))] bottom-[calc(var(--bottom-bar-h)+16px)] z-30 flex size-14 items-center justify-center rounded-shape-lg bg-primary-container text-on-primary-container shadow-e3 hover:shadow-e4"
						>
							<Icon class="size-6" aria-hidden="true" />
						</a>
					{/snippet}
				</Tooltip.Trigger>
				<Tooltip.Content side="left">{fab.label()}</Tooltip.Content>
			</Tooltip.Root>
		</Tooltip.Provider>
	</aside>
{/if}
