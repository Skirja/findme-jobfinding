<script lang="ts">
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { employmentLabel, levelLabel } from '#lib/features/jobs-manage/labels.js';
	import type { JobCategory } from '#lib/features/jobs-manage/types.js';
	import { selectClass } from '#lib/features/profile/form.js';
	import { m } from '#lib/paraglide/messages.js';
	import { EMPLOYMENT_TYPES, LEVELS, emptyFilters, filtersSchema, type Filters } from './params';

	/**
	 * The search filters (FR-312). `draft` holds the edits, owned by the page so a keyword
	 * search carries them too; "Apply" sends them to the URL, which is the single source of the
	 * filters, and a new URL resets the draft.
	 */
	let {
		filters,
		draft = $bindable(),
		categories,
		onapply
	}: {
		filters: Filters;
		draft: Filters;
		categories: JobCategory[];
		onapply: (f: Filters) => void;
	} = $props();
	// Inline validation (NFR-307): the range is checked while typing.
	const salaryError = $derived(
		draft.salary_min !== null && draft.salary_max !== null && draft.salary_min > draft.salary_max
	);

	function toggle<T>(list: T[], v: T): T[] {
		return list.includes(v) ? list.filter((x) => x !== v) : [...list, v];
	}

	function num(v: string): number | null {
		const t = v.trim();
		return /^\d{1,15}$/.test(t) ? Number(t) : null;
	}

	function submit(e: SubmitEvent) {
		e.preventDefault();
		const next = { ...$state.snapshot(draft), page: 1 };
		const r = filtersSchema.safeParse(next);
		if (r.success) onapply(r.data);
	}

	function reset() {
		// Clear the local edits too: when the URL already has no filters the navigation
		// changes nothing and the draft would keep them.
		const cleared = { ...emptyFilters(), q: filters.q, sort: filters.sort };
		Object.assign(draft, structuredClone(cleared));
		onapply(cleared);
	}
</script>

<form class="flex flex-col gap-5" onsubmit={submit} aria-label={m.search_filters()} novalidate>
	<fieldset class="flex flex-col gap-2">
		<legend class="mb-1 text-sm font-semibold">{m.jobs_field_employment_type()}</legend>
		{#each EMPLOYMENT_TYPES as t (t)}
			<label class="flex items-center gap-2 text-sm">
				<input
					type="checkbox"
					class="size-4 accent-primary"
					checked={draft.employment_type.includes(t)}
					onchange={() => (draft.employment_type = toggle(draft.employment_type, t))}
				/>
				{employmentLabel(t)}
			</label>
		{/each}
	</fieldset>

	<fieldset class="flex flex-col gap-2">
		<legend class="mb-1 text-sm font-semibold">{m.jobs_field_experience_level()}</legend>
		{#each LEVELS as l (l)}
			<label class="flex items-center gap-2 text-sm">
				<input
					type="checkbox"
					class="size-4 accent-primary"
					checked={draft.experience_level.includes(l)}
					onchange={() => (draft.experience_level = toggle(draft.experience_level, l))}
				/>
				{levelLabel(l)}
			</label>
		{/each}
	</fieldset>

	<label class="flex flex-col gap-1.5 text-sm">
		<span class="font-semibold">{m.jobs_field_category()}</span>
		<select class={selectClass} bind:value={draft.category_id}>
			<option value="">{m.search_any()}</option>
			{#each categories as c (c.id)}
				<optgroup label={c.name}>
					<option value={c.id}>{m.search_category_all({ name: c.name })}</option>
					{#each c.children as child (child.id)}
						<option value={child.id}>{child.name}</option>
					{/each}
				</optgroup>
			{/each}
		</select>
	</label>

	<div class="flex flex-col gap-3">
		<span class="text-sm font-semibold">{m.jobs_section_location()}</span>
		<Input
			placeholder={m.search_city()}
			aria-label={m.search_city()}
			maxlength={100}
			bind:value={draft.location_city}
		/>
		<Input
			placeholder={m.search_province()}
			aria-label={m.search_province()}
			maxlength={100}
			bind:value={draft.location_province}
		/>
		<select class={selectClass} aria-label={m.search_work_mode()} bind:value={draft.is_remote}>
			<option value="">{m.search_work_mode_any()}</option>
			<option value="true">{m.search_work_mode_remote()}</option>
			<option value="false">{m.search_work_mode_onsite()}</option>
		</select>
	</div>

	<fieldset class="flex flex-col gap-2">
		<legend class="mb-1 text-sm font-semibold">{m.search_salary()}</legend>
		<div class="grid grid-cols-2 gap-2">
			<Input
				inputmode="numeric"
				placeholder={m.search_salary_min()}
				aria-label={m.search_salary_min()}
				aria-invalid={salaryError}
				aria-describedby={salaryError ? 'salary-error' : undefined}
				value={draft.salary_min ?? ''}
				oninput={(e) => (draft.salary_min = num(e.currentTarget.value))}
			/>
			<Input
				inputmode="numeric"
				placeholder={m.search_salary_max()}
				aria-label={m.search_salary_max()}
				aria-invalid={salaryError}
				value={draft.salary_max ?? ''}
				oninput={(e) => (draft.salary_max = num(e.currentTarget.value))}
			/>
		</div>
		{#if salaryError}
			<p id="salary-error" class="text-sm text-destructive" role="alert">
				{m.search_salary_error()}
			</p>
		{/if}
	</fieldset>

	<label class="flex flex-col gap-1.5 text-sm">
		<span class="font-semibold">{m.search_experience()}</span>
		<Input
			type="number"
			min={0}
			max={50}
			placeholder={m.search_experience_hint()}
			aria-label={m.search_experience()}
			value={draft.experience_years_min ?? ''}
			oninput={(e) => {
				const v = num(e.currentTarget.value);
				draft.experience_years_min = v === null ? null : Math.min(v, 50);
			}}
		/>
	</label>

	<div class="flex gap-2">
		<Button type="submit" class="flex-1">{m.search_apply()}</Button>
		<Button type="button" variant="outline" onclick={reset}>{m.search_reset()}</Button>
	</div>
</form>
