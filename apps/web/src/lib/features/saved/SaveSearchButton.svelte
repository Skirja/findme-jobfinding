<script lang="ts">
	import BellPlusIcon from '@lucide/svelte/icons/bell-plus';
	import { toast } from 'svelte-sonner';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import type { Filters } from '#lib/features/job-search/params.js';
	import { localized, type LocalizedPath } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
	import { suggestedName, toSavedFilter } from './filters';
	import { createCreateSavedSearch } from './queries';
	import SavedSearchForm from './SavedSearchForm.svelte';
	import type { SavedSearchForm as FormValues } from './schemas';

	/**
	 * "Save this search" of the search page (FR-354): the current filters, a name and an alert
	 * frequency. A visitor is sent to log in and come back; other roles do not see it.
	 */
	let { filters }: { filters: Filters } = $props();

	const create = createCreateSavedSearch();
	let open = $state(false);
	const isSeeker = $derived(session.status === 'authenticated' && session.role === 'seeker');
	const loginHref = $derived(
		`${localized('/login')}?next=${encodeURIComponent(page.url.pathname + page.url.search)}` as LocalizedPath
	);

	async function save(v: FormValues) {
		await create.mutateAsync({
			name: v.name,
			alert_frequency: v.alert_frequency,
			filter_params: toSavedFilter(filters)
		});
		open = false;
		toast.success(m.saved_search_created_toast(), {
			action: {
				label: m.saved_manage_searches(),
				onClick: () => goto(resolve(localized('/seeker/saved/searches')))
			}
		});
	}
</script>

{#if session.status === 'anonymous'}
	<a
		href={resolve(loginHref)}
		class={[buttonVariants({ variant: 'outline' }), 'max-sm:h-11']}
		data-testid="save-search-login"
	>
		<BellPlusIcon aria-hidden="true" />
		{m.saved_save_search()}
	</a>
{:else if isSeeker}
	<Button
		variant="outline"
		class="max-sm:h-11"
		onclick={() => (open = true)}
		data-testid="save-search"
	>
		<BellPlusIcon aria-hidden="true" />
		{m.saved_save_search()}
	</Button>
	<Dialog.Root bind:open>
		<Dialog.Content class="sm:max-w-md" data-testid="save-search-dialog">
			<Dialog.Header>
				<Dialog.Title>{m.saved_save_search_title()}</Dialog.Title>
				<Dialog.Description>{m.saved_save_search_body()}</Dialog.Description>
			</Dialog.Header>
			{#if open}
				<SavedSearchForm
					initial={{ name: suggestedName(filters), alert_frequency: 'daily' }}
					submitLabel={m.saved_save_search()}
					onSave={save}
				/>
			{/if}
		</Dialog.Content>
	</Dialog.Root>
{/if}
