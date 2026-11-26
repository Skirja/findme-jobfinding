<script lang="ts">
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import { focusAndReveal } from '#lib/components/patterns/focus.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { employmentLabel, experienceLevelLabel } from '#lib/features/profile/labels.js';
	import { m } from '#lib/paraglide/messages.js';
	import { CITY_MAX, scoreFieldInvalid, TALENT_EMPLOYMENT_TYPES, TALENT_LEVELS } from './params';
	import SkillFilter from './SkillFilter.svelte';
	import type { EmploymentType, ExperienceLevel, TalentDraft } from './types';

	/**
	 * The talent pool filters (FR-361, employer-13): one "Terapkan" model. Every field edits
	 * `draft`, owned by the page; nothing is searched until the user applies it. In the side panel
	 * the form has its own "Terapkan" and "Hapus semua filter"; in the bottom sheet (`inSheet`)
	 * the sheet footer holds them and submits this form through its `id`.
	 */
	let {
		id,
		draft = $bindable(),
		inSheet = false,
		onapply,
		onreset
	}: {
		id: string;
		draft: TalentDraft;
		inSheet?: boolean;
		onapply: () => void;
		onreset: () => void;
	} = $props();

	const scoreInvalid = $derived(scoreFieldInvalid(draft.minAtsScore));
	const typeOptions = TALENT_EMPLOYMENT_TYPES.map((t) => ({ value: t, label: employmentLabel(t) }));
	const levelOptions = TALENT_LEVELS.map((l) => ({ value: l, label: experienceLevelLabel(l) }));

	/** Takes focus to the minimum score field, where its error is shown. */
	export function focusScore() {
		focusAndReveal(document.getElementById(`${id}-score`));
	}

	function submit(e: SubmitEvent) {
		e.preventDefault();
		onapply();
	}
</script>

<form {id} class="flex flex-col gap-5" onsubmit={submit} novalidate>
	<div class="flex flex-col gap-2">
		<Label for="{id}-city">{m.talent_filter_city()}</Label>
		<Input
			id="{id}-city"
			maxlength={CITY_MAX}
			placeholder={m.talent_filter_city_placeholder()}
			bind:value={draft.city}
			data-testid="talent-city"
		/>
	</div>
	<div class="flex flex-col gap-2">
		<Label for="{id}-score">{m.talent_filter_min_ats()}</Label>
		<Input
			id="{id}-score"
			type="number"
			inputmode="numeric"
			min={0}
			max={100}
			step={1}
			bind:value={draft.minAtsScore}
			aria-invalid={scoreInvalid || undefined}
			aria-describedby={scoreInvalid ? `${id}-score-error` : undefined}
			data-testid="talent-min-ats"
		/>
		{#if scoreInvalid}
			<p id="{id}-score-error" class="text-body-sm text-destructive">{m.talent_v_score()}</p>
		{/if}
	</div>
	<div class="flex flex-col gap-2">
		<Label for="{id}-employment">{m.talent_filter_employment()}</Label>
		<NativeSelect
			id="{id}-employment"
			value={draft.employmentType ?? ''}
			placeholder={m.talent_filter_any()}
			options={typeOptions}
			onchange={(e: Event & { currentTarget: HTMLSelectElement }) =>
				(draft.employmentType = (e.currentTarget.value || null) as EmploymentType | null)}
			data-testid="talent-employment"
		/>
	</div>
	<div class="flex flex-col gap-2">
		<Label for="{id}-level">{m.talent_filter_level()}</Label>
		<NativeSelect
			id="{id}-level"
			value={draft.experienceLevel ?? ''}
			placeholder={m.talent_filter_any()}
			options={levelOptions}
			onchange={(e: Event & { currentTarget: HTMLSelectElement }) =>
				(draft.experienceLevel = (e.currentTarget.value || null) as ExperienceLevel | null)}
			data-testid="talent-level"
		/>
	</div>
	<SkillFilter
		id="{id}-skill"
		label={m.talent_filter_skill()}
		value={draft.skill}
		onchange={(skill) => (draft.skill = skill)}
	/>
	<SkillFilter
		id="{id}-badge"
		label={m.talent_filter_badge()}
		value={draft.badgeSkill}
		onchange={(skill) => (draft.badgeSkill = skill)}
	/>
	{#if !inSheet}
		<div class="flex flex-col gap-2">
			<Button type="submit" data-testid="talent-filters-apply">{m.talent_filter_apply()}</Button>
			<Button type="button" variant="outline" onclick={onreset} data-testid="talent-reset">
				{m.talent_filter_reset()}
			</Button>
		</div>
	{/if}
</form>
