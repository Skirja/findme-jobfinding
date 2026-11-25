<script lang="ts">
	import type { Snippet } from 'svelte';
	import { mergeProps } from 'bits-ui';
	import { Button, type ButtonProps } from '#lib/components/ui/button/index.js';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';

	/**
	 * An icon-only button that always carries a tooltip (design-system-22, ADR-0037 decision 4).
	 * `label` is the accessible name and, unless `tooltip` adds state to it, the tooltip text, so
	 * what sighted pointer users read matches what assistive tech announces. It needs the
	 * `Tooltip.Provider` of the root layout. Props from an outer trigger (a dropdown menu) are
	 * merged with the tooltip's own, so both keep their handlers.
	 */
	type Props = Omit<ButtonProps, 'children' | 'aria-label'> & {
		label: string;
		/** Tooltip text when it says more than the name, for example the current state. */
		tooltip?: string;
		side?: 'top' | 'right' | 'bottom' | 'left';
		children: Snippet;
	};

	let {
		label,
		tooltip,
		side = 'bottom',
		variant = 'ghost',
		size = 'icon',
		ref = $bindable(null),
		children,
		...rest
	}: Props = $props();
</script>

<Tooltip.Root>
	<Tooltip.Trigger>
		{#snippet child({ props })}
			<Button
				{...mergeProps(rest, props)}
				bind:ref
				{variant}
				{size}
				aria-label={label}
				data-icon-button=""
			>
				{@render children()}
			</Button>
		{/snippet}
	</Tooltip.Trigger>
	<Tooltip.Content {side}>{tooltip ?? label}</Tooltip.Content>
</Tooltip.Root>
