<script lang="ts">
	import ExternalLinkIcon from '@lucide/svelte/icons/external-link';
	import FileTextIcon from '@lucide/svelte/icons/file-text';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { decisionErrorMessage } from './errors';
	import { createEvidenceQuery } from './queries';
	import type { CampusStudent } from './types';

	/**
	 * The evidence of an affiliation request inside the detail (FR-803, campus-admin-14): an image
	 * shows inline; a file the browser cannot show as an image (a PDF; the CSP allows no frames)
	 * says so. Either way a link opens the presigned URL in a new tab, without an opener.
	 */
	let { student }: { student: CampusStudent } = $props();

	const evidence = createEvidenceQuery(() => (student.has_evidence ? student.id : ''));
	const url = $derived(evidence.data?.url ?? '');
	// Each URL starts as an image; a failed load marks it as one the pane cannot show.
	let broken = $derived.by(() => {
		void url;
		return false;
	});
</script>

<div class="flex flex-col gap-3">
	{#if !student.has_evidence}
		<p class="text-body-md text-on-surface-variant">{m.campus_evidence_none()}</p>
	{:else if evidence.isPending}
		<Loading variant="card" rows={1} />
	{:else if evidence.isError}
		<ErrorState
			headingLevel={3}
			description={decisionErrorMessage(evidence.error)}
			retry={() => evidence.refetch()}
		/>
	{:else if url}
		{#if broken}
			<div
				class="flex items-center gap-3 rounded-shape-lg bg-surface-container-high p-4 text-body-md text-on-surface-variant"
			>
				<FileTextIcon class="size-6 shrink-0" aria-hidden="true" />
				<p>{m.campus_evidence_not_image()}</p>
			</div>
		{:else}
			<img
				src={url}
				alt={m.campus_evidence_alt({ name: student.full_name })}
				class="max-h-96 w-full rounded-shape-lg border border-outline-variant bg-surface-container-high object-contain"
				referrerpolicy="no-referrer"
				onerror={() => (broken = true)}
			/>
		{/if}
		<a
			href={url}
			target="_blank"
			rel="external noopener noreferrer"
			class="{buttonVariants({ variant: 'outline' })} w-fit max-sm:min-h-11"
		>
			<ExternalLinkIcon aria-hidden="true" />
			{m.campus_evidence_open()}
		</a>
	{/if}
</div>
