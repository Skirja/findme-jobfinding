<script lang="ts">
	import { untrack } from 'svelte';
	import { resolve } from '$app/paths';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod4 } from 'sveltekit-superforms/adapters';
	import { toast } from 'svelte-sonner';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { selectClass } from '#lib/features/profile/form.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { listErrors, submitError } from './errors';
	import JobDescription from './JobDescription.svelte';
	import { employmentLabel, levelLabel, visibilityLabel } from './labels';
	import {
		createCategoriesQuery,
		createCreateJob,
		createEntitlementsQuery,
		createUpdateJob
	} from './queries';
	import {
		createBody,
		EMPLOYMENT_TYPES,
		EXPERIENCE_LEVELS,
		jakartaToday,
		jobInitial,
		jobSchema,
		LIMITS,
		updateBody,
		VISIBILITIES,
		type Audience
	} from './schemas';
	import CampusPicker from '#lib/features/campus/CampusPicker.svelte';
	import { createMyOrganizationQuery } from '#lib/features/organization/queries.js';
	import { session } from '#lib/session.svelte.js';
	import AiGenerate from './ai-generate.svelte';
	import SkillPicker from './SkillPicker.svelte';
	import type { Job } from './types';

	/**
	 * The job editor (FR-301, FR-302, FR-310): content, type and level, category, location,
	 * salary range, internship duration and dates, skills and the premium flags the plan allows.
	 * Without `job` it creates a draft; with it, it edits that job.
	 */
	let {
		job,
		campus,
		onSaved
	}: {
		job?: Job;
		/** Fixes a new job to campus_only for this campus (a campus organization, FR-802). */
		campus?: Audience;
		onSaved: (job: Job, created: boolean) => void;
	} = $props();

	const create = createCreateJob();
	const update = createUpdateJob();
	const categories = createCategoriesQuery();
	const entitlements = createEntitlementsQuery();
	// The company name of the AI draft (FR-641); the page has already loaded the organization.
	const organization = createMyOrganizationQuery();
	let formError = $state<string | null>(null);
	let preview = $state(false);
	const today = jakartaToday();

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
			async onUpdate({ form: f }) {
				formError = null;
				if (!f.valid) return;
				try {
					if (job) {
						const saved = await update.mutateAsync({ id: job.id, body: updateBody(f.data) });
						toast.success(m.jobs_saved());
						onSaved(saved, false);
					} else {
						const saved = await create.mutateAsync(createBody(f.data));
						toast.success(m.jobs_created());
						onSaved(saved, true);
					}
				} catch (err) {
					formError = submitError(f, err);
				}
			}
		}
	);
	const { form: formData, enhance, submitting, errors } = form;

	// Only employers generate job descriptions with AI (ADR-0027 §1).
	const aiAllowed = $derived(session.role === 'employer' && !campus);
	const featuredAllowed = $derived(entitlements.data?.featured ?? false);
	const sponsoredAllowed = $derived(entitlements.data?.sponsored ?? false);
	const descriptionLength = $derived($formData.description.trim().length);
	// The audience is chosen once, on a new job of a company; a campus's job is fixed to it.
	const audienceEditable = $derived(!job && !campus);
	const picked = $derived(
		$formData.audience_organization_id
			? { id: $formData.audience_organization_id, name: $formData.audience_name }
			: null
	);
</script>

<FormAlert message={formError ?? listErrors($errors._errors)[0] ?? null} />
<form method="POST" use:enhance class="flex flex-col gap-6" novalidate>
	<section class="flex flex-col gap-4" aria-labelledby="job-basics">
		<h2 id="job-basics" class="text-lg font-semibold">{m.jobs_section_basics()}</h2>
		<Form.Field {form} name="title">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.jobs_field_title()}</Form.Label>
					<Input {...props} maxlength={LIMITS.titleMax} bind:value={$formData.title} />
				{/snippet}
			</Form.Control>
			<Form.Description>{m.jobs_field_title_hint({ min: LIMITS.titleMin })}</Form.Description>
			<Form.FieldErrors />
		</Form.Field>
		<div class="grid gap-4 sm:grid-cols-2">
			<Form.Field {form} name="employment_type">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.jobs_field_employment_type()}</Form.Label>
						<select {...props} class={selectClass} bind:value={$formData.employment_type}>
							{#each EMPLOYMENT_TYPES as t (t)}
								<option value={t}>{employmentLabel(t)}</option>
							{/each}
						</select>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="experience_level">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.jobs_field_experience_level()}</Form.Label>
						<select {...props} class={selectClass} bind:value={$formData.experience_level}>
							{#each EXPERIENCE_LEVELS as l (l)}
								<option value={l}>{levelLabel(l)}</option>
							{/each}
						</select>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="category_id">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.jobs_field_category()}</Form.Label>
						<select
							{...props}
							class={selectClass}
							bind:value={$formData.category_id}
							disabled={categories.isPending}
						>
							<option value="">{m.jobs_field_category_none()}</option>
							{#each categories.data ?? [] as c (c.id)}
								<optgroup label={c.name}>
									<option value={c.id}>{c.name}</option>
									{#each c.children as child (child.id)}
										<option value={child.id}>{child.name}</option>
									{/each}
								</optgroup>
							{/each}
						</select>
					{/snippet}
				</Form.Control>
				{#if categories.isError}
					<p class="text-sm text-destructive">{m.jobs_categories_error()}</p>
				{/if}
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="experience_years_min">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.jobs_field_experience_years()}</Form.Label>
						<Input
							{...props}
							type="number"
							min="0"
							max="50"
							inputmode="numeric"
							bind:value={$formData.experience_years_min}
						/>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
		</div>
	</section>

	<section class="flex flex-col gap-4" aria-labelledby="job-audience">
		<h2 id="job-audience" class="text-lg font-semibold">{m.jobs_section_audience()}</h2>
		{#if audienceEditable}
			<Form.Field {form} name="visibility">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.jobs_field_visibility()}</Form.Label>
						<select
							{...props}
							class={selectClass}
							bind:value={$formData.visibility}
							onchange={() => {
								if ($formData.visibility === 'public') {
									$formData.audience_organization_id = '';
									$formData.audience_name = '';
								}
							}}
						>
							{#each VISIBILITIES as v (v)}
								<option value={v}>{visibilityLabel(v)}</option>
							{/each}
						</select>
					{/snippet}
				</Form.Control>
				<Form.Description>{m.jobs_field_visibility_hint()}</Form.Description>
				<Form.FieldErrors />
			</Form.Field>
			{#if $formData.visibility === 'campus_only'}
				<Form.Field {form} name="audience_organization_id">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>{m.jobs_field_audience()}</Form.Label>
							<CampusPicker
								id={props.id}
								value={picked}
								invalid={!!$errors.audience_organization_id}
								onSelect={(c) => {
									$formData.audience_organization_id = c?.id ?? '';
									$formData.audience_name = c?.name ?? '';
								}}
							/>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>
			{/if}
		{:else if $formData.visibility === 'campus_only'}
			<p class="rounded-lg border bg-muted/50 px-4 py-3 text-sm" data-testid="job-audience">
				{campus ? m.jobs_audience_fixed({ campus: campus.name }) : m.jobs_audience_campus_only()}
			</p>
		{:else}
			<p class="text-sm text-muted-foreground" data-testid="job-audience">
				{visibilityLabel('public')}
			</p>
		{/if}
	</section>

	<section class="flex flex-col gap-4" aria-labelledby="job-content">
		<div class="flex flex-wrap items-center justify-between gap-2">
			<h2 id="job-content" class="text-lg font-semibold">{m.jobs_section_content()}</h2>
			<div class="flex flex-wrap gap-2">
				{#if aiAllowed}
					<AiGenerate
						title={$formData.title}
						skills={[...$formData.required_skills, ...$formData.nice_to_have_skills]}
						employmentType={$formData.employment_type}
						experienceLevel={$formData.experience_level}
						companyName={organization.data?.name ?? ''}
						hasContent={$formData.description.trim() !== '' || $formData.requirements.trim() !== ''}
						onApply={(draft, title) => {
							// An empty editor title takes the title the draft was written for.
							if ($formData.title.trim() === '') $formData.title = title;
							$formData.description = draft.description;
							$formData.requirements = draft.requirements;
							toast.success(m.jobs_ai_applied());
						}}
					/>
				{/if}
				<Button variant="outline" size="sm" onclick={() => (preview = !preview)}>
					{preview ? m.jobs_preview_hide() : m.jobs_preview_show()}
				</Button>
			</div>
		</div>
		<Form.Field {form} name="description">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.jobs_field_description()}</Form.Label>
					<Textarea
						{...props}
						rows={10}
						maxlength={LIMITS.descriptionMax}
						bind:value={$formData.description}
					/>
				{/snippet}
			</Form.Control>
			<Form.Description>
				{m.jobs_field_description_hint({
					min: LIMITS.descriptionMin,
					count: descriptionLength
				})}
			</Form.Description>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="requirements">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.jobs_field_requirements()}</Form.Label>
					<Textarea
						{...props}
						rows={6}
						maxlength={LIMITS.requirementsMax}
						bind:value={$formData.requirements}
					/>
				{/snippet}
			</Form.Control>
			<Form.Description>{m.jobs_field_requirements_hint()}</Form.Description>
			<Form.FieldErrors />
		</Form.Field>
		{#if preview}
			<div class="flex flex-col gap-4 rounded-xl border bg-muted/30 p-4" aria-live="polite">
				<h3 class="font-semibold">{m.jobs_preview_title()}</h3>
				<JobDescription text={$formData.description} />
				{#if $formData.requirements.trim() !== ''}
					<h4 class="font-medium">{m.jobs_field_requirements()}</h4>
					<JobDescription text={$formData.requirements} />
				{/if}
			</div>
		{/if}
	</section>

	<section class="flex flex-col gap-4" aria-labelledby="job-where">
		<h2 id="job-where" class="text-lg font-semibold">{m.jobs_section_location()}</h2>
		<div class="grid gap-4 sm:grid-cols-2">
			<Form.Field {form} name="location_city">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.jobs_field_city()}</Form.Label>
						<Input {...props} maxlength={LIMITS.locationMax} bind:value={$formData.location_city} />
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="location_province">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.jobs_field_province()}</Form.Label>
						<Input
							{...props}
							maxlength={LIMITS.locationMax}
							bind:value={$formData.location_province}
						/>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
		</div>
		<Form.Field {form} name="is_remote" class="flex flex-row items-center gap-2">
			<Form.Control>
				{#snippet children({ props })}
					<Checkbox {...props} bind:checked={$formData.is_remote} />
					<Form.Label class="font-normal">{m.jobs_field_remote()}</Form.Label>
				{/snippet}
			</Form.Control>
		</Form.Field>
	</section>

	<section class="flex flex-col gap-4" aria-labelledby="job-terms">
		<h2 id="job-terms" class="text-lg font-semibold">{m.jobs_section_terms()}</h2>
		<div class="grid gap-4 sm:grid-cols-3">
			<Form.Field {form} name="salary_min">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.jobs_field_salary_min()}</Form.Label>
						<Input
							{...props}
							type="number"
							min="0"
							step="1"
							inputmode="numeric"
							bind:value={$formData.salary_min}
						/>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="salary_max">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.jobs_field_salary_max()}</Form.Label>
						<Input
							{...props}
							type="number"
							min="0"
							step="1"
							inputmode="numeric"
							bind:value={$formData.salary_max}
						/>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="currency">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.jobs_field_currency()}</Form.Label>
						<Input
							{...props}
							maxlength={3}
							autocapitalize="characters"
							bind:value={$formData.currency}
						/>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="duration_months">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.jobs_field_duration()}</Form.Label>
						<Input
							{...props}
							type="number"
							min="1"
							max="60"
							inputmode="numeric"
							bind:value={$formData.duration_months}
						/>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="start_date">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.jobs_field_start_date()}</Form.Label>
						<Input {...props} type="date" bind:value={$formData.start_date} />
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="application_deadline">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.jobs_field_deadline()}</Form.Label>
						<Input {...props} type="date" min={today} bind:value={$formData.application_deadline} />
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
		</div>
	</section>

	<section class="flex flex-col gap-4" aria-labelledby="job-skills">
		<h2 id="job-skills" class="text-lg font-semibold">{m.jobs_section_skills()}</h2>
		<SkillPicker
			id="required-skills"
			label={m.jobs_field_required_skills()}
			bind:value={$formData.required_skills}
			exclude={$formData.nice_to_have_skills}
			invalid={listErrors($errors.required_skills).length > 0}
		/>
		{#if listErrors($errors.required_skills).length > 0}
			<p class="text-sm text-destructive">{listErrors($errors.required_skills).join(' ')}</p>
		{/if}
		<SkillPicker
			id="nice-skills"
			label={m.jobs_field_nice_skills()}
			bind:value={$formData.nice_to_have_skills}
			exclude={$formData.required_skills}
			invalid={listErrors($errors.nice_to_have_skills).length > 0}
		/>
		{#if listErrors($errors.nice_to_have_skills).length > 0}
			<p class="text-sm text-destructive">{listErrors($errors.nice_to_have_skills).join(' ')}</p>
		{/if}
	</section>

	<section class="flex flex-col gap-3" aria-labelledby="job-premium">
		<h2 id="job-premium" class="text-lg font-semibold">{m.jobs_section_premium()}</h2>
		<Form.Field {form} name="is_featured" class="flex flex-row items-center gap-2">
			<Form.Control>
				{#snippet children({ props })}
					<Checkbox
						{...props}
						bind:checked={$formData.is_featured}
						disabled={!featuredAllowed && !$formData.is_featured}
					/>
					<Form.Label class="font-normal">{m.jobs_field_featured()}</Form.Label>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="is_sponsored" class="flex flex-row items-center gap-2">
			<Form.Control>
				{#snippet children({ props })}
					<Checkbox
						{...props}
						bind:checked={$formData.is_sponsored}
						disabled={!sponsoredAllowed && !$formData.is_sponsored}
					/>
					<Form.Label class="font-normal">{m.jobs_field_sponsored()}</Form.Label>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		{#if !campus && entitlements.isSuccess && (!featuredAllowed || !sponsoredAllowed)}
			<p class="text-sm text-muted-foreground">
				{m.jobs_premium_locked()}
				<a class="underline" href={resolve(localized('/employer/billing'))}
					>{m.jobs_premium_upgrade()}</a
				>
			</p>
		{:else if entitlements.isError}
			<p class="text-sm text-muted-foreground">{m.jobs_premium_unknown()}</p>
		{/if}
	</section>

	<Form.Button disabled={$submitting} class="self-start">
		{#if $submitting}
			{m.jobs_saving()}
		{:else}
			{job ? m.jobs_save() : m.jobs_create_submit()}
		{/if}
	</Form.Button>
</form>
