<script lang="ts">
	import { untrack } from 'svelte';
	import type { SuperForm } from 'sveltekit-superforms';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { jakartaToday, type JobForm } from '../schemas';
	import MoneyInput from './MoneyInput.svelte';

	/**
	 * Step "Kompensasi" of the job editor (FR-301, FR-310, employer-08): the salary range as
	 * grouped amounts, the currency (a select that starts at IDR; the contract takes any 3-letter
	 * code), the duration for internships only, the start date and the application deadline.
	 */
	let { form }: { form: SuperForm<JobForm> } = $props();

	// The step is mounted per step with the editor's one form, which never changes.
	const { form: formData } = untrack(() => form);
	const today = jakartaToday();
	const locale = getLocale();
	const COMMON = ['IDR', 'USD', 'SGD'];
	const names = new Intl.DisplayNames(locale === 'en' ? 'en-US' : 'id-ID', { type: 'currency' });
	// A job saved with another code keeps it as a choice.
	const currencies = $derived(
		[...new Set([...COMMON, $formData.currency])]
			.filter((c) => /^[A-Z]{3}$/.test(c))
			.map((c) => ({ value: c, label: `${c} · ${names.of(c) ?? c}` }))
	);
	const internship = $derived($formData.employment_type === 'internship');
</script>

<div class="grid gap-4 sm:grid-cols-2">
	<Form.Field {form} name="salary_min">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.jobs_field_salary_min()}</Form.Label>
				<MoneyInput
					{...props}
					value={$formData.salary_min}
					currency={$formData.currency}
					onvalue={(v) => ($formData.salary_min = v)}
				/>
			{/snippet}
		</Form.Control>
		<Form.Description>{m.jobs_salary_hint()}</Form.Description>
		<Form.FieldErrors />
	</Form.Field>
	<Form.Field {form} name="salary_max">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.jobs_field_salary_max()}</Form.Label>
				<MoneyInput
					{...props}
					value={$formData.salary_max}
					currency={$formData.currency}
					onvalue={(v) => ($formData.salary_max = v)}
				/>
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<Form.Field {form} name="currency">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.jobs_field_currency()}</Form.Label>
				<NativeSelect {...props} options={currencies} bind:value={$formData.currency} />
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	{#if internship}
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
			<Form.Description>{m.jobs_duration_hint()}</Form.Description>
			<Form.FieldErrors />
		</Form.Field>
	{/if}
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
