<script lang="ts">
	// Test-only host for one job card (TC-UX-310): the query provider of the root layout around
	// it, in a results column as narrow as the list-detail layout's at 1280px.
	import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';
	import JobCard from './JobCard.svelte';
	import type { JobListItem } from './types';

	let {
		job,
		onselect,
		selected = false
	}: { job: JobListItem; onselect?: (job: JobListItem) => void; selected?: boolean } = $props();

	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
</script>

<QueryClientProvider {client}>
	<div class="w-[28rem] p-4">
		<JobCard {job} {onselect} {selected} previewId="job-preview" headingLevel={3} />
	</div>
	<section id="job-preview" aria-label="preview"></section>
</QueryClientProvider>
