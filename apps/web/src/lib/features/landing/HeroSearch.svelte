<script lang="ts">
	import SearchIcon from '@lucide/svelte/icons/search';
	import { resolve } from '$app/paths';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized, type LocalizedPath } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { cn } from '#lib/utils.js';

	/**
	 * The landing search bar (design §B.3, audit public-02, design-system-19): a plain GET form
	 * to `/jobs`, so it works before the app hydrates or without JavaScript, plus quick searches
	 * on filters the search really has (FR-312).
	 */
	const id = $props.id();

	const jobs = localized('/jobs');
	const quick = [
		{ label: m.jobs_type_internship, query: 'employment_type=internship' },
		{ label: m.jobs_type_full_time, query: 'employment_type=full_time' },
		{ label: m.jobs_remote, query: 'is_remote=true' }
	];
</script>

<div class="flex w-full max-w-2xl flex-col gap-4">
	<form action={resolve(jobs)} method="get" role="search" class="relative">
		<label for="{id}-q" class="sr-only">{m.home_search_label()}</label>
		<SearchIcon
			class="pointer-events-none absolute top-1/2 left-5 size-5 -translate-y-1/2 text-on-surface-variant"
			aria-hidden="true"
		/>
		<input
			id="{id}-q"
			type="search"
			name="q"
			maxlength="200"
			autocomplete="off"
			enterkeyhint="search"
			placeholder={m.home_search_placeholder()}
			class="h-14 w-full min-w-0 rounded-shape-full border border-outline-variant bg-surface-container-high pr-24 pl-13 text-body-lg text-on-surface placeholder:text-on-surface-variant [&::-webkit-search-cancel-button]:hidden"
		/>
		<button
			type="submit"
			class={cn(buttonVariants(), 'absolute top-1/2 right-1.5 -translate-y-1/2 sm:right-2')}
		>
			{m.home_search_submit()}
		</button>
	</form>

	<ul aria-label={m.home_search_quick()} class="flex flex-wrap gap-2">
		{#each quick as chip (chip.query)}
			<li>
				<a
					href={resolve(`${jobs}?${chip.query}` as LocalizedPath)}
					class="state-layer inline-flex h-8 items-center rounded-shape-sm border border-outline-variant px-3 text-label-lg text-on-surface-variant max-sm:h-11 max-sm:px-4"
				>
					{chip.label()}
				</a>
			</li>
		{/each}
	</ul>
</div>
