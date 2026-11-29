<script lang="ts">
	import { onDestroy, untrack } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { isApiError } from '#lib/api/errors.js';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import { createResumesQuery } from '#lib/features/profile/queries.js';
	import { resumeUploadHref } from '#lib/features/profile/sections.js';
	import { submitError } from '#lib/forms/submit.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { param, urlState } from '#lib/url-state.svelte.js';
	import AiProgressPanel from './AiProgressPanel.svelte';
	import AnalysisResult from './AnalysisResult.svelte';
	import { analyzeFormMessages } from './errors';
	import { resumeStages } from './progress';
	import { createAnalysesQuery, createAnalysisQuery, createAnalyzeResume } from './queries';
	import { analyzeSchema, HISTORY_ID } from './schemas';

	/**
	 * The ATS resume analyzer (FR-611–FR-617): pick a resume, analyze it, read the score,
	 * suggestions, keywords and format issues, and reopen earlier analyses (FR-616). The shown
	 * analysis and the history page live in the URL (`?analysis=<id>&page=<n>`, TDD §7.5). While
	 * an analysis runs, a staged progress panel shows and the history stays open (seeker-14).
	 */
	const locale = getLocale();
	const resumes = createResumesQuery();
	const analyze = createAnalyzeResume();

	const view = urlState({
		analysis: param.string('', { max: 36, pattern: HISTORY_ID }),
		page: param.number(1, { min: 1, integer: true })
	});
	const history = createAnalysesQuery(() => view.values.page);
	/** The first history page, for the newest analysis whatever page the history shows. */
	const latest = createAnalysesQuery(() => 1);
	/** The shown analysis: the one picked (or linked), else the newest. */
	const shown = $derived(view.values.analysis || latest.data?.items[0]?.id || null);
	const analysis = createAnalysisQuery(() => shown);
	/** An analysis from the history was opened while a new one runs. */
	let browsing = $state(false);
	let mounted = true;
	onDestroy(() => (mounted = false));

	function show(id: string) {
		if ($submitting) browsing = true;
		void view.set({ analysis: id });
	}

	let formError = $state<string | null>(null);
	const form = superForm(defaults({ resume_id: '' }, zod4(analyzeSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(analyzeSchema),
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid) return;
			browsing = false;
			try {
				const a = await analyze.mutateAsync(f.data.resume_id);
				toast.success(m.ai_resume_analyzed_toast());
				// The page may be gone by now: never write this page's query onto another one.
				if (mounted) void view.set({ analysis: a.id });
			} catch (err) {
				formError = submitError(f, err, analyzeFormMessages);
			}
		}
	});
	const { form: formData, enhance, submitting } = form;

	// Preselect the primary resume once the list arrives.
	$effect(() => {
		const list = resumes.data;
		if (!list || list.length === 0 || untrack(() => $formData.resume_id)) return;
		$formData.resume_id = (list.find((r) => r.is_primary) ?? list[0]).id;
	});

	/**
	 * "Unggah CV" opens the resume section of the profile and comes back here (seeker-13), to this
	 * page in the current locale: the path in the URL decides the language.
	 */
	const uploadHref = $derived(localized(resumeUploadHref(page.url.pathname)));
</script>

<svelte:head>
	<title>{m.ai_resume_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-5xl flex-col gap-6">
	<PageHeader title={m.ai_resume_title()} description={m.ai_resume_subtitle()} />

	{#if resumes.isPending}
		<Loading variant="lines" rows={2} />
	{:else if resumes.isError}
		<ErrorState error={resumes.error} retry={() => resumes.refetch()} />
	{:else if resumes.data.length === 0}
		<Empty title={m.ai_resume_no_resumes_title()} description={m.ai_resume_no_resumes_body()}>
			{#snippet action()}
				<a href={resolve(uploadHref)} class={buttonVariants()}>
					{m.ai_resume_upload()}
				</a>
			{/snippet}
		</Empty>
	{:else}
		<form
			method="POST"
			use:enhance
			novalidate
			class="flex flex-col gap-3 rounded-shape-xl border border-outline-variant p-4"
			data-testid="analyze-form"
		>
			<FormAlert message={formError} />
			<div class="flex flex-col gap-3 sm:flex-row sm:items-end">
				<Form.Field {form} name="resume_id" class="min-w-0 flex-1">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>{m.ai_resume_pick()}</Form.Label>
							<NativeSelect
								{...props}
								bind:value={$formData.resume_id}
								data-testid="analyze-resume"
							>
								<option value="" disabled>{m.ai_resume_pick_placeholder()}</option>
								{#each resumes.data as r (r.id)}
									<option value={r.id}>{r.file_name}</option>
								{/each}
							</NativeSelect>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>
				<Form.Button disabled={$submitting} class="max-sm:min-h-11" data-testid="analyze-submit">
					{$submitting ? m.ai_resume_analyzing() : m.ai_resume_analyze()}
				</Form.Button>
			</div>
			<p class="text-body-sm text-on-surface-variant">{m.ai_working_note()}</p>
		</form>
	{/if}

	<div class="grid grid-cols-1 gap-6 lg:grid-cols-[1fr_18rem]">
		<div class="flex min-w-0 flex-col gap-6">
			{#if $submitting}
				<AiProgressPanel title={m.ai_progress_resume_title()} stages={resumeStages()} />
			{/if}
			{#if !$submitting || browsing}
				{#if shown === null && latest.isPending}
					<Loading variant="detail" rows={6} />
				{:else if shown === null}
					<!-- Without a CV the "Belum ada CV" state above is the only empty state (seeker-10). -->
					{#if resumes.data?.length}
						<Empty title={m.ai_result_empty_title()} description={m.ai_result_empty_body()} />
					{/if}
				{:else if analysis.isPending}
					<Loading variant="detail" rows={6} />
				{:else if analysis.isError}
					{#if isApiError(analysis.error) && analysis.error.status === 404}
						<Empty title={m.ai_result_empty_title()} description={m.ai_item_not_found()} />
					{:else}
						<ErrorState error={analysis.error} retry={() => analysis.refetch()} />
					{/if}
				{:else}
					<AnalysisResult analysis={analysis.data} />
				{/if}
			{/if}
		</div>

		<aside class="flex flex-col gap-3" aria-labelledby="analysis-history-title">
			<h2 id="analysis-history-title" class="text-title-lg">{m.ai_history_title()}</h2>
			{#if history.isPending}
				<Loading variant="list" rows={3} />
			{:else if history.isError}
				<ErrorState error={history.error} retry={() => history.refetch()} />
			{:else if history.data.items.length === 0}
				<p class="text-body-md text-on-surface-variant">{m.ai_history_empty()}</p>
			{:else}
				<ul class="flex flex-col gap-2" data-testid="analysis-history">
					{#each history.data.items as h (h.id)}
						<li>
							<button
								type="button"
								class={[
									'state-layer flex min-h-11 w-full flex-col items-start gap-0.5 rounded-shape-md border p-3 text-left',
									h.id === shown
										? 'border-primary bg-secondary-container text-on-secondary-container'
										: 'border-outline-variant'
								]}
								aria-current={h.id === shown ? 'true' : undefined}
								onclick={() => show(h.id)}
								data-testid="analysis-history-item"
							>
								<span class="w-full truncate font-medium">{h.resume_file_name}</span>
								<span class="text-body-md">{m.ai_score_of({ score: h.ats_score })}</span>
								<span class="text-body-sm text-on-surface-variant">
									{formatLocalDate(h.analyzed_at, locale)}
								</span>
							</button>
						</li>
					{/each}
				</ul>
				<Pager
					page={view.values.page}
					total={history.data.meta.total_pages}
					label={m.ai_history_pager()}
					focusTarget="#analysis-history-title"
					href={(p) => view.href({ page: p })}
					onchange={(p) => view.set({ page: p }, { push: true })}
				/>
			{/if}
		</aside>
	</div>
</div>
