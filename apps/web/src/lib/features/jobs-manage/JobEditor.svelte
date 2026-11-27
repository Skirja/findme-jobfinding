<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { fromAction } from 'svelte/attachments';
	import { fly } from 'svelte/transition';
	import { MediaQuery } from 'svelte/reactivity';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { toast } from 'svelte-sonner';
	import { focusAndReveal } from '#lib/components/patterns/focus.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { durations, easings, motionParams } from '#lib/design/motion.js';
	import type { JobOrganization } from '#lib/features/job-search/types.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
	import { unsavedGuard } from '#lib/unsaved.svelte.js';
	import EditorActions, { type EditorMode, type SaveIntent } from './editor/EditorActions.svelte';
	import EditorStepper from './editor/EditorStepper.svelte';
	import LivePreview from './editor/LivePreview.svelte';
	import StepBasics from './editor/StepBasics.svelte';
	import StepCompensation from './editor/StepCompensation.svelte';
	import StepDetails from './editor/StepDetails.svelte';
	import StepReview from './editor/StepReview.svelte';
	import StepTarget from './editor/StepTarget.svelte';
	import { scrollFocusable } from './editor/attachments';
	import { STEPS, invalidFields, stepOf, type JobField } from './editor/steps';
	import { submitError } from './errors';
	import { createCreateJob, createUpdateJob } from './queries';
	import { createBody, jobInitial, jobSchema, updateBody, type Audience } from './schemas';
	import type { Job } from './types';

	/**
	 * The job editor (FR-301, FR-302, FR-310; design doc §B.11): one Superforms form in five steps
	 * (Dasar, Detail, Kompensasi, Target, Tinjau) with a shared-axis move between them (a fade
	 * under reduced motion). A step opens once the steps before it are valid. Next to it, from
	 * 1280px, the live preview shows the job as job seekers will see it; below that the preview is
	 * a tab. The action bar at the bottom saves the draft or, with unsaved input, saves and then
	 * asks to publish (H-09); a failed save opens the step of the first invalid field and focuses
	 * it. Unsaved input asks before leaving the page. Without `job` it creates a draft.
	 */
	let {
		job,
		campus,
		companyName = '',
		organization,
		onSaved,
		onPublish
	}: {
		job?: Job;
		/** Fixes a new job to campus_only for this campus (a campus organization, FR-802). */
		campus?: Audience;
		/** The caller's organization name, named in an AI draft (FR-641). */
		companyName?: string;
		/** The caller's organization as job seekers see it, for the preview. */
		organization: JobOrganization;
		/** After a successful save; `publish` when the employer chose "Simpan & terbitkan". */
		onSaved: (job: Job, created: boolean, publish: boolean) => void;
		/** Opens the publish confirmation of the saved, unchanged draft. */
		onPublish: (job: { id: string; title: string }) => void;
	} = $props();

	const create = createCreateJob();
	const update = createUpdateJob();
	const sideBySide = new MediaQuery('min-width: 1280px');
	let formError = $state<string | null>(null);
	let step = $state(0);
	/** +1 when moving forward, -1 back: the direction of the shared-axis move. */
	let direction = $state(1);
	let view = $state<'form' | 'preview'>('form');
	let intent: SaveIntent = 'save';
	let panel = $state<HTMLElement | null>(null);

	// The form is seeded once from the job loaded by the page.
	const form = superForm(
		defaults(
			untrack(() => jobInitial(job, campus)),
			zod4(jobSchema)
		),
		{
			SPA: true,
			resetForm: false,
			dataType: 'json',
			validators: zod4(jobSchema),
			// The first invalid field may be on another step: the editor opens it and focuses it.
			scrollToError: 'off',
			autoFocusOnError: false,
			async onUpdate({ form: f }) {
				formError = null;
				const publish = intent === 'publish';
				intent = 'save';
				if (!f.valid) {
					await showFirstError();
					return;
				}
				try {
					const saved = job
						? await update.mutateAsync({ id: job.id, body: updateBody(f.data) })
						: await create.mutateAsync(createBody(f.data));
					savedInput = snapshot(f.data);
					if (!publish) toast.success(job ? m.jobs_saved() : m.jobs_created());
					onSaved(saved, !job, publish);
				} catch (err) {
					formError = submitError(f, err);
					await showFirstError();
				}
			}
		}
	);
	const { form: formData, enhance, submitting, errors, allErrors } = form;

	// The input as last saved: Superforms clears its tainted state after every submit, a failed
	// one included, so unsaved input is a difference from this snapshot (T3, H-09). Salary text
	// that is not an amount reaches the form as NaN, which JSON writes as null: it is kept apart,
	// so typing it into an empty salary still counts as unsaved.
	function snapshot(data: unknown): string {
		return JSON.stringify(data, (_, v: unknown) =>
			typeof v === 'number' && Number.isNaN(v) ? 'NaN' : v
		);
	}
	let savedInput = $state(snapshot(untrack(() => $formData)));
	const dirty = $derived(snapshot($formData) !== savedInput);
	unsavedGuard(() => dirty, { message: m.jobs_unsaved() });

	const mode = $derived<EditorMode>(!job ? 'new' : job.status === 'draft' ? 'draft' : 'active');
	// Only employers generate job descriptions with AI (ADR-0027 §1).
	const aiAllowed = $derived(session.role === 'employer');
	// The audience is chosen once, on a new job of a company; a campus's job is fixed to it.
	const audienceEditable = $derived(!job && !campus);
	const invalid = $derived(invalidFields($formData));
	const errorFields = $derived(
		new Set($allErrors.map((e) => e.path.split(/[.[]/)[0]).filter((p) => p !== '_errors'))
	);
	const motion = $derived(
		motionParams({
			x: 30 * direction,
			duration: durations.medium2,
			easing: easings.emphDecel
		})
	);

	async function go(next: number) {
		if (next === step || next < 0 || next >= STEPS.length) return;
		direction = next > step ? 1 : -1;
		step = next;
		view = 'form';
		await tick();
		focusAndReveal(() => panel?.querySelector<HTMLElement>('h2') ?? null);
	}

	/** Shows the errors of the current step; moves on only when it has none. */
	async function next() {
		const result = await form.validateForm({ update: false });
		const found = result.errors as Record<string, unknown>;
		const fields = STEPS[step].fields;
		errors.update((current) => {
			const merged: Record<string, unknown> = { ...current };
			for (const f of fields) merged[f] = found[f];
			return merged as typeof current;
		});
		if (fields.some((f) => found[f] !== undefined)) {
			await focusInvalid();
			return;
		}
		await go(step + 1);
	}

	/** Opens the step of the first field with an error and focuses that field. */
	async function showFirstError() {
		await tick();
		const first = [...errorFields]
			.filter((f): f is JobField => stepOf(f as JobField) >= 0)
			.sort((a, b) => stepOf(a) - stepOf(b))[0];
		if (first !== undefined && stepOf(first) !== step) {
			direction = stepOf(first) > step ? 1 : -1;
			step = stepOf(first);
			view = 'form';
		}
		await focusInvalid();
	}

	async function focusInvalid() {
		await tick();
		focusAndReveal(
			() =>
				panel?.querySelector<HTMLElement>('[aria-invalid="true"]') ??
				panel?.querySelector<HTMLElement>('h2') ??
				null
		);
	}

	const keepPanel = (node: HTMLElement) => {
		panel = node;
		return () => {
			if (panel === node) panel = null;
		};
	};

	function onTabKey(event: KeyboardEvent) {
		if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return;
		event.preventDefault();
		view = view === 'form' ? 'preview' : 'form';
		document.getElementById(`job-editor-tab-${view}`)?.focus();
	}
</script>

<div class="flex flex-col gap-4">
	<EditorStepper current={step} {invalid} onGo={go} />

	{#if !sideBySide.current}
		<div
			role="tablist"
			aria-label={m.jobs_editor_view()}
			class="flex w-fit gap-0.5 rounded-shape-full bg-surface-container-high p-1"
		>
			{#each [{ id: 'form', label: m.jobs_tab_form() }, { id: 'preview', label: m.jobs_tab_preview() }] as tab (tab.id)}
				<button
					type="button"
					role="tab"
					id="job-editor-tab-{tab.id}"
					aria-selected={view === tab.id}
					aria-controls="job-editor-panel-{tab.id}"
					tabindex={view === tab.id ? 0 : -1}
					class={[
						'state-layer min-h-10 rounded-shape-full px-4 text-label-lg max-sm:min-h-11',
						view === tab.id
							? 'bg-secondary-container text-on-secondary-container'
							: 'text-on-surface-variant'
					]}
					onclick={() => (view = tab.id as 'form' | 'preview')}
					onkeydown={onTabKey}
				>
					{tab.label}
				</button>
			{/each}
		</div>
	{/if}

	<div
		class={[
			'grid gap-6',
			sideBySide.current && 'grid-cols-[minmax(0,1fr)_minmax(0,30rem)] items-start'
		]}
	>
		<div
			id="job-editor-panel-form"
			role={sideBySide.current ? undefined : 'tabpanel'}
			aria-labelledby={sideBySide.current ? undefined : 'job-editor-tab-form'}
			hidden={!sideBySide.current && view !== 'form'}
			class="min-w-0"
		>
			<!-- At least a viewport tall, so the action bar always sits stuck to the bottom of the
				viewport: a message appearing above it (a blur validation) never moves it. -->
			<form
				method="POST"
				{@attach fromAction(enhance)}
				class="flex min-h-[calc(100dvh-var(--header-h))] flex-col gap-4"
				novalidate
			>
				{#if !audienceEditable && $formData.visibility === 'campus_only'}
					<!-- A fixed campus audience is context for every step, so it sits above them. -->
					<p
						class="rounded-shape-md bg-surface-container-high px-4 py-3 text-body-md text-on-surface"
						data-testid="job-audience"
					>
						{campus
							? m.jobs_audience_fixed({ campus: campus.name })
							: m.jobs_audience_campus_only()}
					</p>
				{/if}
				<p class="text-body-sm text-on-surface-variant">{m.jobs_required_legend()}</p>
				{#key step}
					<section
						{@attach keepPanel}
						class="flex flex-col gap-4"
						aria-labelledby="job-step-heading"
						in:fly={motion}
					>
						<h2 id="job-step-heading" class="text-title-lg text-on-surface outline-none">
							{STEPS[step].label()}
						</h2>
						{#if STEPS[step].id === 'basics'}
							<StepBasics {form} {aiAllowed} {companyName} />
						{:else if STEPS[step].id === 'details'}
							<StepDetails {form} />
						{:else if STEPS[step].id === 'compensation'}
							<StepCompensation {form} />
						{:else if STEPS[step].id === 'target'}
							<StepTarget {form} {audienceEditable} {campus} />
						{:else}
							<StepReview data={$formData} onEdit={go} />
						{/if}
					</section>
				{/key}

				<div class="flex flex-wrap justify-between gap-2">
					{#if step > 0}
						<Button variant="outline" onclick={() => go(step - 1)}>
							{m.jobs_step_prev({ step: STEPS[step - 1].label() })}
						</Button>
					{:else}
						<span></span>
					{/if}
					{#if step < STEPS.length - 1}
						<Button variant="tonal" onclick={next}>
							{m.jobs_step_next({ step: STEPS[step + 1].label() })}
						</Button>
					{/if}
				</div>

				<EditorActions
					class="mt-auto"
					{mode}
					{dirty}
					submitting={$submitting}
					errorCount={errorFields.size}
					{formError}
					onShowErrors={showFirstError}
					onIntent={(i) => (intent = i)}
					onPublish={() => job && onPublish({ id: job.id, title: job.title })}
				/>
			</form>
		</div>

		{#if sideBySide.current}
			<aside
				{@attach scrollFocusable}
				aria-label={m.jobs_preview_label()}
				class="sticky top-[calc(var(--header-h)+1rem)] max-h-[calc(100dvh-var(--header-h)-2rem)] overflow-y-auto"
			>
				<LivePreview data={$formData} {organization} {job} />
			</aside>
		{:else}
			<div
				id="job-editor-panel-preview"
				role="tabpanel"
				aria-labelledby="job-editor-tab-preview"
				hidden={view !== 'preview'}
			>
				{#if view === 'preview'}
					<LivePreview data={$formData} {organization} {job} />
				{/if}
			</div>
		{/if}
	</div>
</div>
