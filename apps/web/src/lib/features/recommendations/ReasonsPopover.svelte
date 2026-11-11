<script lang="ts">
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import InfoIcon from '@lucide/svelte/icons/info';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Popover from '#lib/components/ui/popover/index.js';
	import { m } from '#lib/paraglide/messages.js';

	/** Why a job was recommended (FR-603), in a popover. */
	let { reasons }: { reasons: string[] } = $props();
</script>

<Popover.Root>
	<Popover.Trigger
		class={buttonVariants({ variant: 'ghost', size: 'sm', class: 'min-h-11 sm:min-h-8' })}
		data-testid="rec-why"
	>
		<InfoIcon class="size-4" aria-hidden="true" />
		{m.rec_why()}
	</Popover.Trigger>
	<Popover.Content class="w-80 max-w-[calc(100vw-2rem)]" align="start">
		<Popover.Header>
			<Popover.Title>{m.rec_why_title()}</Popover.Title>
		</Popover.Header>
		{#if reasons.length === 0}
			<p class="text-sm text-muted-foreground">{m.rec_why_none()}</p>
		{:else}
			<ul class="flex flex-col gap-2 text-sm" data-testid="rec-reasons">
				{#each reasons as reason (reason)}
					<li class="flex gap-2">
						<CircleCheckIcon class="mt-0.5 size-4 shrink-0 text-primary" aria-hidden="true" />
						<span>{reason}</span>
					</li>
				{/each}
			</ul>
		{/if}
	</Popover.Content>
</Popover.Root>
