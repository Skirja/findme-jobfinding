<script lang="ts">
	import CheckIcon from '@lucide/svelte/icons/check';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { createCampusDirectoryQuery } from './queries';

	/**
	 * Picks a campus organization from the public directory (`GET /organizations/campuses`): the
	 * campus of an affiliation request (FR-803) or the audience of a campus-only job (FR-802).
	 */
	let {
		id,
		value,
		invalid = false,
		onSelect
	}: {
		id: string;
		value: { id: string; name: string } | null;
		invalid?: boolean;
		onSelect: (campus: { id: string; name: string } | null) => void;
	} = $props();

	let typed = $state('');
	let term = $state('');
	let timer: ReturnType<typeof setTimeout> | undefined;

	function onInput() {
		clearTimeout(timer);
		timer = setTimeout(() => (term = typed), 300);
	}

	const campuses = createCampusDirectoryQuery(() => term);
</script>

{#if value}
	<div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border px-3 py-2">
		<span class="flex items-center gap-2 font-medium" data-testid="picked-campus">
			<CheckIcon class="size-4 text-primary" aria-hidden="true" />
			{value.name}
		</span>
		<Button variant="ghost" size="sm" onclick={() => onSelect(null)}>
			{m.campus_picker_change()}
		</Button>
	</div>
{:else}
	<div class="flex flex-col gap-2">
		<Input
			class="max-sm:min-h-11"
			{id}
			type="search"
			placeholder={m.campus_picker_placeholder()}
			aria-invalid={invalid ? 'true' : undefined}
			bind:value={typed}
			oninput={onInput}
			autocomplete="off"
		/>
		{#if campuses.isPending}
			<p class="text-sm text-muted-foreground" aria-live="polite">{m.campus_picker_loading()}</p>
		{:else if campuses.isError}
			<p class="text-sm text-destructive" role="alert">{m.campus_picker_error()}</p>
		{:else if campuses.data.items.length === 0}
			<p class="text-sm text-muted-foreground" aria-live="polite">{m.campus_picker_empty()}</p>
		{:else}
			<ul
				class="flex max-h-56 flex-col overflow-y-auto rounded-lg border"
				aria-label={m.campus_picker_results()}
			>
				{#each campuses.data.items as c (c.id)}
					<li>
						<button
							type="button"
							class="min-h-11 w-full px-3 py-2 text-left text-sm hover:bg-muted focus-visible:bg-muted focus-visible:outline-none"
							onclick={() => onSelect({ id: c.id, name: c.name })}
						>
							{c.name}
							{#if c.verification_status === 'verified'}
								<span class="ml-1 text-xs text-primary">· {m.campus_picker_verified()}</span>
							{/if}
						</button>
					</li>
				{/each}
			</ul>
		{/if}
	</div>
{/if}
