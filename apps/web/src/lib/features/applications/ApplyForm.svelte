<script lang="ts">
	import { resolve } from '$app/paths';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { createResumesQuery } from '#lib/features/profile/queries.js';
	import type { LocalizedPath } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import ApplyFields from './ApplyFields.svelte';
	import { newIdempotencyKey } from './idempotency';
	import type { ApplyForm } from './schemas';
	import type { ApplicationCreated } from './types';

	/**
	 * The body of the apply dialog: loads the seeker's resumes (only while the dialog is open)
	 * and holds one `Idempotency-Key` for this opening of the dialog. `draft` is the input kept
	 * by the panel, so closing the dialog does not lose the cover letter (seeker-17); without a
	 * resume, "Unggah CV" goes to `uploadHref` (seeker-13).
	 */
	let {
		jobId,
		draft = $bindable(),
		uploadHref,
		onApplied,
		onAlreadyApplied
	}: {
		jobId: string;
		draft: ApplyForm;
		uploadHref: LocalizedPath;
		onApplied: (app: ApplicationCreated) => void;
		onAlreadyApplied: () => void;
	} = $props();

	const resumes = createResumesQuery();
	const idempotencyKey = newIdempotencyKey();
</script>

{#if resumes.isPending}
	<Loading rows={3} />
{:else if resumes.isError}
	<ErrorState error={resumes.error} retry={() => resumes.refetch()} />
{:else if resumes.data.length === 0}
	<div
		class="flex flex-col items-start gap-3 rounded-lg border px-4 py-4"
		data-testid="apply-no-resume"
	>
		<p class="text-sm">{m.apps_no_resume_body()}</p>
		<a href={resolve(uploadHref)} class={buttonVariants({ class: 'max-sm:min-h-11' })}>
			{m.apps_upload_resume()}
		</a>
	</div>
{:else}
	<ApplyFields
		{jobId}
		resumes={resumes.data}
		{idempotencyKey}
		bind:draft
		{onApplied}
		{onAlreadyApplied}
	/>
{/if}
