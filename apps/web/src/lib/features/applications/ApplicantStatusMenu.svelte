<script lang="ts">
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { nextStatuses, statusLabel } from './status';
	import type { ApplicationStatus, TargetStatus } from './types';

	/** The status change menu of one applicant: only the valid next statuses (FR-337). */
	let {
		status,
		name,
		disabled = false,
		onChoose
	}: {
		status: ApplicationStatus;
		name: string;
		disabled?: boolean;
		onChoose: (s: TargetStatus) => void;
	} = $props();

	const targets = $derived(nextStatuses(status));
</script>

{#if targets.length === 0}
	<span class="text-xs text-muted-foreground" data-testid="status-final"
		>{m.apps_status_final()}</span
	>
{:else}
	<DropdownMenu.Root>
		<DropdownMenu.Trigger {disabled}>
			{#snippet child({ props })}
				<Button
					{...props}
					variant="outline"
					size="sm"
					aria-label={m.apps_change_status_for({ name })}
					data-testid="status-menu"
				>
					{m.apps_change_status()}
					<ChevronDownIcon aria-hidden="true" />
				</Button>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content align="end">
			{#each targets as t (t)}
				<DropdownMenu.Item
					onSelect={() => onChoose(t)}
					data-testid="status-option"
					data-status={t}
					variant={t === 'rejected' ? 'destructive' : 'default'}
				>
					{statusLabel(t)}
				</DropdownMenu.Item>
			{/each}
		</DropdownMenu.Content>
	</DropdownMenu.Root>
{/if}
