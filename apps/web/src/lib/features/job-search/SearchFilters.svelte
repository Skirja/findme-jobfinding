<script lang="ts">
	import { untrack } from 'svelte';
	import CheckIcon from '@lucide/svelte/icons/check';
	import { focusAndReveal } from '#lib/components/patterns/focus.js';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Toggle } from '#lib/components/ui/toggle/index.js';
	import * as ToggleGroup from '#lib/components/ui/toggle-group/index.js';
	import { employmentLabel, levelLabel } from '#lib/features/jobs-manage/labels.js';
	import type { JobCategory } from '#lib/features/jobs-manage/types.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { EMPLOYMENT_TYPES, LEVELS, emptyFilters, filtersSchema, type Filters } from './params';
	import SalaryField from './SalaryField.svelte';

	/**
	 * The search filters (FR-312, design doc §B.4). `draft` holds the edits, owned by the page so
	 * a keyword search carries them too; "Apply" sends them to the URL, which is the single source
	 * of the filters, and new filters in the URL reset the draft (`filters` is the applied set,
	 * without the page or the previewed job). Employment type and level are filter chips,
	 * the work mode a connected button group. In the sidebar the form has its own buttons; in the
	 * mobile sheet (`inSheet`) the sheet footer submits it through the form `id`.
	 */
	let {
		id,
		filters,
		draft = $bindable(),
		categories,
		inSheet = false,
		onapply
	}: {
		id: string;
		filters: Filters;
		draft: Filters;
		categories: JobCategory[];
		inSheet?: boolean;
		onapply: (f: Filters) => void;
	} = $props();

	const locale = getLocale();
	// Inline validation (NFR-307): the range is checked while typing.
	const salaryError = $derived(
		draft.salary_min !== null && draft.salary_max !== null && draft.salary_min > draft.salary_max
	);
	// Bumped by "Reset" so the salary fields drop typed text even when the URL does not change.
	let resets = $state(0);
	// Each salary field rewrites its text when the applied filters change or on reset: so does
	// its error flag.
	let minInvalid = $derived.by(() => {
		void [filters, resets];
		return false;
	});
	let maxInvalid = $derived.by(() => {
		void [filters, resets];
		return false;
	});
	// The amounts the salary fields show: the draft's when the applied filters change or on
	// reset, so after "Reset" in the sheet the fields show what its footer applies. Typing is
	// not tracked, so the text is never regrouped under the caret.
	const shownSalary = $derived.by(() => {
		void [filters, resets];
		return untrack(() => ({ min: draft.salary_min, max: draft.salary_max }));
	});
	let form: HTMLFormElement | null = null;
	const keepForm = (node: HTMLFormElement) => {
		form = node;
		return () => (form = null);
	};

	/** `list` with `v` switched on or off, in the order of `all` so the URL stays canonical. */
	function toggle<T>(all: T[], list: T[], v: T, on: boolean): T[] {
		return all.filter((x) => (x === v ? on : list.includes(x)));
	}

	function num(v: string): number | null {
		const t = v.trim();
		return /^\d{1,15}$/.test(t) ? Number(t) : null;
	}

	/**
	 * Whether a field holds text the filters cannot use (a salary that is not an amount); the
	 * first such field gets focus, where its error is shown.
	 */
	export function blocked(): boolean {
		if (!minInvalid && !maxInvalid) return false;
		form?.querySelector<HTMLInputElement>('input[aria-invalid="true"]')?.focus();
		return true;
	}

	/**
	 * Takes focus to the first salary field and scrolls it into view when the edits cannot be
	 * applied (an inverted range): the field carries the range error in its description.
	 */
	export function revealError() {
		focusAndReveal(form?.querySelector<HTMLInputElement>(`#${CSS.escape(id)}-salary-min`));
	}

	function submit(e: SubmitEvent) {
		e.preventDefault();
		if (blocked()) return;
		const r = filtersSchema.safeParse({ ...$state.snapshot(draft), page: 1 });
		if (r.success) onapply(r.data);
		else revealError();
	}

	/** Clears the edits; the sidebar also applies at once, the sheet waits for its footer. */
	export function reset() {
		// Clear the local edits too: when the URL already has no filters the navigation
		// changes nothing and the draft would keep them.
		const cleared = { ...emptyFilters(), q: filters.q, sort: filters.sort };
		Object.assign(draft, structuredClone(cleared));
		resets++;
		if (!inSheet) onapply(cleared);
	}
</script>

<form
	{@attach keepForm}
	{id}
	class="flex flex-col gap-6"
	onsubmit={submit}
	aria-label={m.search_filters()}
	novalidate
>
	<fieldset class="flex flex-col gap-3">
		<legend class="mb-3 text-title-sm text-on-surface">{m.jobs_field_employment_type()}</legend>
		<div class="flex flex-wrap gap-x-2 gap-y-4">
			{#each EMPLOYMENT_TYPES as t (t)}
				{@const pressed = draft.employment_type.includes(t)}
				<Toggle
					size="chip"
					variant="outline"
					{pressed}
					onPressedChange={(on) =>
						(draft.employment_type = toggle(EMPLOYMENT_TYPES, draft.employment_type, t, on))}
				>
					{#if pressed}<CheckIcon data-icon="inline-start" aria-hidden="true" />{/if}
					{employmentLabel(t)}
				</Toggle>
			{/each}
		</div>
	</fieldset>

	<fieldset class="flex flex-col gap-3">
		<legend class="mb-3 text-title-sm text-on-surface">{m.jobs_field_experience_level()}</legend>
		<div class="flex flex-wrap gap-x-2 gap-y-4">
			{#each LEVELS as l (l)}
				{@const pressed = draft.experience_level.includes(l)}
				<Toggle
					size="chip"
					variant="outline"
					{pressed}
					onPressedChange={(on) =>
						(draft.experience_level = toggle(LEVELS, draft.experience_level, l, on))}
				>
					{#if pressed}<CheckIcon data-icon="inline-start" aria-hidden="true" />{/if}
					{levelLabel(l)}
				</Toggle>
			{/each}
		</div>
	</fieldset>

	<fieldset class="flex flex-col">
		<legend class="mb-3 text-title-sm text-on-surface">{m.search_work_mode()}</legend>
		<ToggleGroup.Root
			type="single"
			size="sm"
			class="w-full"
			value={draft.is_remote || 'any'}
			onValueChange={(v: string) => (draft.is_remote = v === 'true' || v === 'false' ? v : '')}
		>
			<ToggleGroup.Item value="any" class="flex-1 px-2">{m.search_work_mode_all()}</ToggleGroup.Item
			>
			<ToggleGroup.Item value="true" class="flex-1 px-2">
				{m.search_work_mode_remote_short()}
			</ToggleGroup.Item>
			<ToggleGroup.Item value="false" class="flex-1 px-2">
				{m.search_work_mode_onsite_short()}
			</ToggleGroup.Item>
		</ToggleGroup.Root>
	</fieldset>

	<fieldset class="flex flex-col gap-3">
		<legend class="mb-3 text-title-sm text-on-surface">{m.jobs_section_location()}</legend>
		<label class="flex flex-col gap-1.5 text-body-md text-on-surface-variant">
			{m.search_city()}
			<Input maxlength={100} autocomplete="address-level2" bind:value={draft.location_city} />
		</label>
		<label class="flex flex-col gap-1.5 text-body-md text-on-surface-variant">
			{m.search_province()}
			<Input maxlength={100} autocomplete="address-level1" bind:value={draft.location_province} />
		</label>
	</fieldset>

	<label class="flex flex-col gap-1.5">
		<span class="text-title-sm text-on-surface">{m.jobs_field_category()}</span>
		<NativeSelect bind:value={draft.category_id}>
			<option value="">{m.search_any()}</option>
			{#each categories as c (c.id)}
				<optgroup label={c.name}>
					<option value={c.id}>{m.search_category_all({ name: c.name })}</option>
					{#each c.children as child (child.id)}
						<option value={child.id}>{child.name}</option>
					{/each}
				</optgroup>
			{/each}
		</NativeSelect>
	</label>

	<fieldset class="flex flex-col gap-3">
		<legend class="mb-3 text-title-sm text-on-surface">{m.search_salary()}</legend>
		{#key resets}
			<div class="grid grid-cols-1 gap-3 min-[360px]:grid-cols-2">
				<SalaryField
					id="{id}-salary-min"
					label={m.search_salary_min()}
					value={shownSalary.min}
					{locale}
					describedby={salaryError ? `${id}-salary-range` : undefined}
					onvalue={(v) => (draft.salary_min = v)}
					oninvalid={(v) => (minInvalid = v)}
				/>
				<SalaryField
					id="{id}-salary-max"
					label={m.search_salary_max()}
					value={shownSalary.max}
					{locale}
					describedby={salaryError ? `${id}-salary-range` : undefined}
					onvalue={(v) => (draft.salary_max = v)}
					oninvalid={(v) => (maxInvalid = v)}
				/>
			</div>
		{/key}
		{#if salaryError}
			<p id="{id}-salary-range" class="text-body-sm text-destructive" role="alert">
				{m.search_salary_error()}
			</p>
		{/if}
	</fieldset>

	<label class="flex flex-col gap-1.5">
		<span class="text-title-sm text-on-surface">{m.search_experience()}</span>
		<Input
			type="number"
			min={0}
			max={50}
			placeholder={m.search_experience_hint()}
			value={draft.experience_years_min ?? ''}
			oninput={(e) => {
				const v = num(e.currentTarget.value);
				draft.experience_years_min = v === null ? null : Math.min(v, 50);
			}}
		/>
	</label>

	{#if !inSheet}
		<div class="flex gap-2">
			<Button type="submit" class="flex-1">{m.search_apply()}</Button>
			<Button type="button" variant="outline" onclick={reset}>{m.search_reset()}</Button>
		</div>
	{/if}
</form>
