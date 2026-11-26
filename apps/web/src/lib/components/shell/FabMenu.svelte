<script lang="ts">
	import EllipsisVerticalIcon from '@lucide/svelte/icons/ellipsis-vertical';
	import { resolve } from '$app/paths';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import { canManage } from '#lib/features/organization/labels.js';
	import { createMyOrganizationQuery } from '#lib/features/organization/queries.js';
	import { localized, type NavFabAction } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	/**
	 * The menu button of a FAB with more quick actions (design doc §Z "FAB menu", employer only):
	 * a 48px tonal button that opens the other actions as a menu of links, so the FAB itself
	 * stays the primary action's link, one click away (NFR-308). The compact FAB places it left
	 * of the FAB and opens the menu upwards; the rail places it beside or under its FAB and opens
	 * the menu to the right. It needs the `Tooltip.Provider` of its host. An action for managers
	 * (`managers`) shows only once the caller's organization says they manage it (owner, and HR
	 * of a company or the campus admin, FR-226): a recruiter is never offered an invite they
	 * cannot send.
	 */
	let {
		actions,
		side,
		align,
		class: className
	}: {
		actions: NavFabAction[];
		/** Where the tooltip and the menu open. */
		side: 'top' | 'right';
		align: 'start' | 'end';
		class?: string;
	} = $props();

	const org = createMyOrganizationQuery();
	const manager = $derived(org.data ? canManage(org.data.type, org.data.my_role) : false);
	const shown = $derived(actions.filter((a) => !a.managers || manager));
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger>
		{#snippet child({ props })}
			<IconButton
				{...props}
				label={m.shell_fab_more()}
				{side}
				variant="tonal"
				size="icon-lg"
				data-testid="nav-fab-more"
				class={className}
			>
				<EllipsisVerticalIcon aria-hidden="true" />
			</IconButton>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content {side} {align} class="w-56">
		{#each shown as action (action.href)}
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
