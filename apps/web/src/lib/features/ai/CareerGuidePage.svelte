<script lang="ts">
	import { onDestroy } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { resolve } from '$app/paths';
	import { isApiError } from '#lib/api/errors.js';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { submitError } from '#lib/forms/submit.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { param, urlState } from '#lib/url-state.svelte.js';
	import AiProgressPanel from './AiProgressPanel.svelte';
	import CareerPathResult from './CareerPathResult.svelte';
	import { careerFormMessages } from './errors';
	import { careerStages } from './progress';
	import { createCareerGuide, createCareerPathQuery, createCareerPathsQuery } from './queries';
	import { careerSchema, HISTORY_ID, normalizeRole, ROLE_MAX } from './schemas';

	/**
	 * The career guide (FR-621–FR-625): a target role gives the gap skills, a step path and
	 * resources; earlier guides stay in the history. The shown guide and the history page live in
	 * the URL (`?path=<id>&page=<n>`, TDD §7.5). While a guide is written, a staged progress panel
	 * shows and the history stays open (seeker-14).
	 */
	const locale = getLocale();
	const guide = createCareerGuide();

	const view = urlState({
		path: param.string('', { max: 36, pattern: HISTORY_ID }),
		page: param.number(1, { min: 1, integer: true })
	});
	const history = createCareerPathsQuery(() => view.values.page);
	/** The first history page, for the newest guide whatever page the history shows. */
	const latest = createCareerPathsQuery(() => 1);
	/** The shown guide: the one picked (or linked), else the newest. */
	const shown = $derived(view.values.path || latest.data?.items[0]?.id || null);
	const current = createCareerPathQuery(() => shown);
	/** A guide from the history was opened while a new one is written. */
	let browsing = $state(false);
	/** The role of the guide being written, for the progress stages. */
	let pendingRole = $state('');
	let mounted = true;
	onDestroy(() => (mounted = false));

	function show(id: string) {
		if ($submitting) browsing = true;
		void view.set({ path: id });
	}

	let formError = $state<string | null>(null);
	const form = superForm(defaults({ target_role: '' }, zod4(careerSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(careerSchema),
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid) return;
			browsing = false;
			pendingRole = normalizeRole(f.data.target_role);
			try {
				const p = await guide.mutateAsync(pendingRole);
				toast.success(m.ai_career_generated_toast());
				// The page may be gone by now: never write this page's query onto another one.
				if (mounted) void view.set({ path: p.id });
			} catch (err) {
				formError = submitError(f, err, careerFormMessages);
			}
		}
	});
	const { form: formData, enhance, submitting } = form;
</script>

<svelte:head>
	<title>{m.ai_career_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-5xl flex-col gap-6">
	<PageHeader title={m.ai_career_title()} description={m.ai_career_subtitle()} />

	<form
		method="POST"
		use:enhance
		novalidate
		class="flex flex-col gap-3 rounded-shape-xl border border-outline-variant p-4"
		data-testid="career-form"
	>
		<FormAlert message={formError} />
		<div class="flex flex-col gap-3 sm:flex-row sm:items-start">
			<Form.Field {form} name="target_role" class="min-w-0 flex-1">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.ai_career_field_role()}</Form.Label>
						<Input
							{...props}
							maxlength={ROLE_MAX + 50}
							placeholder={m.ai_career_role_placeholder()}
							bind:value={$formData.target_role}
							data-testid="career-role-input"
						/>
					{/snippet}
				</Form.Control>
				<Form.Description>
					{m.ai_career_profile_hint()}
					<a
						href={resolve(localized('/seeker/profile#skills'))}
						class="text-primary underline underline-offset-4"
					>
						{m.ai_career_edit_skills()}
					</a>
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Button
				disabled={$submitting}
				class="max-sm:min-h-11 sm:mt-[1.375rem]"
				data-testid="career-submit"
			>
				{$submitting ? m.ai_career_generating() : m.ai_career_submit()}
			</Form.Button>
		</div>
		<p class="text-body-sm text-on-surface-variant">{m.ai_working_note()}</p>
	</form>

	<div class="grid grid-cols-1 gap-6 lg:grid-cols-[1fr_18rem]">
		<div class="flex min-w-0 flex-col gap-6">
			{#if $submitting}
				<AiProgressPanel title={m.ai_progress_career_title()} stages={careerStages(pendingRole)} />
			{/if}
			{#if !$submitting || browsing}
				{#if shown === null && latest.isPending}
					<Loading variant="detail" rows={6} />
				{:else if shown === null}
					<Empty
						title={m.ai_career_result_empty_title()}
						description={m.ai_career_result_empty_body()}
					/>
				{:else if current.isPending}
					<Loading variant="detail" rows={6} />
				{:else if current.isError}
					{#if isApiError(current.error) && current.error.status === 404}
						<Empty title={m.ai_career_result_empty_title()} description={m.ai_item_not_found()} />
					{:else}
						<ErrorState error={current.error} retry={() => current.refetch()} />
					{/if}
				{:else}
					<CareerPathResult path={current.data} />
				{/if}
			{/if}
		</div>

		<aside class="flex flex-col gap-3" aria-labelledby="career-history-title">
			<h2 id="career-history-title" class="text-title-lg">{m.ai_history_title()}</h2>
			{#if history.isPending}
				<Loading variant="list" rows={3} />
			{:else if history.isError}
				<ErrorState error={history.error} retry={() => history.refetch()} />
			{:else if history.data.items.length === 0}
				<p class="text-body-md text-on-surface-variant">{m.ai_history_empty()}</p>
			{:else}
				<ul class="flex flex-col gap-2" data-testid="career-history">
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
								data-testid="career-history-item"
							>
								<span class="w-full truncate font-medium">{h.target_role}</span>
								<span class="text-body-sm text-on-surface-variant">
									{formatLocalDate(h.generated_at, locale)}
								</span>
							</button>
						</li>
					{/each}
				</ul>
				<Pager
					page={view.values.page}
					total={history.data.meta.total_pages}
					label={m.ai_history_pager()}
					focusTarget="#career-history-title"
					href={(p) => view.href({ page: p })}
					onchange={(p) => view.set({ page: p }, { push: true })}
				/>
			{/if}
		</aside>
	</div>
</div>
