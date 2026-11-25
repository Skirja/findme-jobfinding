<script lang="ts">
	import { resolve } from '$app/paths';
	import { createResumesQuery } from '#lib/features/profile/queries.js';
	import type { LocalizedPath } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	/**
	 * Which resume quick apply sends (FR-332, seeker-17): the primary one, by name. Without a
	 * primary resume it says so and links to the profile's resumes with the way back
	 * (`uploadHref`, seeker-13). It is the accessible description of the quick apply button
	 * (`id`). It is only mounted for a seeker, so the resumes are never read for anyone else.
	 */
	let {
		id,
		uploadHref,
		docked = false
	}: { id: string; uploadHref: LocalizedPath; docked?: boolean } = $props();

	const resumes = createResumesQuery();
	const primary = $derived(resumes.data?.find((r) => r.is_primary) ?? null);
	const missing = $derived(resumes.data !== undefined && primary === null);
</script>

<p
	{id}
	class={[
		'text-body-sm text-on-surface-variant',
		docked && 'max-lg:truncate',
		missing && 'max-lg:whitespace-normal'
	]}
	data-testid="quick-apply-cv"
>
	{#if primary}
		{m.apps_quick_apply_cv({ name: primary.file_name })}
	{:else if missing}
		{m.apps_quick_apply_no_cv()}
		<a href={resolve(uploadHref)} class="text-primary underline underline-offset-2">
			{m.apps_upload_resume()}
		</a>
	{:else}
		{m.apps_quick_apply_hint()}
	{/if}
</p>
