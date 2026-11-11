<script lang="ts">
	import { untrack } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod4 } from 'sveltekit-superforms/adapters';
	import { replaceState } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page as appPage } from '$app/state';
	import { isApiError } from '#lib/api/errors.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import Pager from '#lib/features/billing/Pager.svelte';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { submitError } from '#lib/forms/submit.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import CareerPathResult from './CareerPathResult.svelte';
	import { careerFormMessages } from './errors';
	import { createCareerGuide, createCareerPathQuery, createCareerPathsQuery } from './queries';
	import { careerSchema, normalizeRole, ROLE_MAX } from './schemas';

	/**
	 * The career guide (FR-621–FR-625): a target role gives the gap skills, a step path and
	 * resources; earlier guides stay in the history. The shown guide is kept in the URL
	 * (`?path=<id>`).
	 */
	const locale = getLocale();
	const guide = createCareerGuide();

	let historyPage = $state(1);
	const history = createCareerPathsQuery(() => historyPage);
	/** The first history page, for the newest guide whatever page the history shows. */
	const latest = createCareerPathsQuery(() => 1);
	let picked = $state<string | null>(untrack(() => appPage.url.searchParams.get('path')));
	/** The shown guide: the one picked (or linked), else the newest. */
	const shown = $derived(picked ?? latest.data?.items[0]?.id ?? null);
	const current = createCareerPathQuery(() => shown);

	function show(id: string) {
		picked = id;
		replaceState(resolve(localized(`/seeker/ai/career?path=${encodeURIComponent(id)}`)), {});
	}

	let formError = $state<string | null>(null);
	const form = superForm(defaults({ target_role: '' }, zod4(careerSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(careerSchema),
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid) return;
			try {
				const p = await guide.mutateAsync(normalizeRole(f.data.target_role));
				show(p.id);
				toast.success(m.ai_career_generated_toast());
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
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.ai_career_title()}</h1>
		<p class="text-muted-foreground">{m.ai_career_subtitle()}</p>
	</div>

	<form
		method="POST"
		use:enhance
		novalidate
		class="flex flex-col gap-3 rounded-xl border p-4"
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
						href={resolve(localized('/seeker/profile'))}
						class="text-primary underline-offset-4 hover:underline"
					>
						{m.ai_career_edit_skills()}
					</a>
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Button
				disabled={$submitting}
				class="min-h-11 sm:mt-[1.375rem] sm:min-h-9"
				data-testid="career-submit"
			>
				{$submitting ? m.ai_career_generating() : m.ai_career_submit()}
			</Form.Button>
		</div>
		<p class="text-xs text-muted-foreground">{m.ai_working_note()}</p>
	</form>

	<div class="grid grid-cols-1 gap-6 lg:grid-cols-[1fr_18rem]">
		<div class="min-w-0">
			{#if guide.isPending}
				<Loading rows={6} label={m.ai_career_generating()} />
			{:else if shown === null && latest.isPending}
				<Loading rows={6} />
			{:else if shown === null}
				<Empty
					title={m.ai_career_result_empty_title()}
					description={m.ai_career_result_empty_body()}
				/>
			{:else if current.isPending}
				<Loading rows={6} />
			{:else if current.isError}
				{#if isApiError(current.error) && current.error.status === 404}
					<Empty title={m.ai_career_result_empty_title()} description={m.ai_item_not_found()} />
				{:else}
					<ErrorState error={current.error} retry={() => current.refetch()} />
				{/if}
			{:else}
				<CareerPathResult path={current.data} />
			{/if}
		</div>

		<aside class="flex flex-col gap-3" aria-labelledby="career-history-title">
			<h2 id="career-history-title" class="text-lg font-semibold">{m.ai_history_title()}</h2>
			{#if history.isPending}
				<Loading rows={3} />
			{:else if history.isError}
				<ErrorState error={history.error} retry={() => history.refetch()} />
			{:else if history.data.items.length === 0}
				<p class="text-sm text-muted-foreground">{m.ai_history_empty()}</p>
			{:else}
				<ul class="flex flex-col gap-2" data-testid="career-history">
					{#each history.data.items as h (h.id)}
						<li>
							<button
								type="button"
								class={[
									'flex min-h-11 w-full flex-col items-start gap-0.5 rounded-lg border p-3 text-left hover:bg-muted',
									h.id === shown && 'border-primary bg-muted'
								]}
								aria-current={h.id === shown ? 'true' : undefined}
								onclick={() => show(h.id)}
								data-testid="career-history-item"
							>
								<span class="w-full truncate font-medium">{h.target_role}</span>
								<span class="text-xs text-muted-foreground">
									{formatLocalDate(h.generated_at, locale)}
								</span>
							</button>
						</li>
					{/each}
				</ul>
				<Pager bind:page={historyPage} total={history.data.meta.total_pages} />
			{/if}
		</aside>
	</div>
</div>
