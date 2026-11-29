<script lang="ts">
	import { Input } from '#lib/components/ui/input/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { formatRupiah, parseRupiah } from './salary';

	/**
	 * One salary bound of the search filters (design doc §B.4, audit public-07). It takes the
	 * amount as people write it ("5.000.000", "5000000", "Rp 5.000.000"), reports the integer to
	 * the filter while typing, groups it again when the field is left, and keeps text that is not
	 * an amount on screen with an inline error instead of dropping it.
	 */
	let {
		id,
		label,
		value,
		locale,
		onvalue,
		oninvalid,
		describedby
	}: {
		id: string;
		label: string;
		/** The applied amount; the text follows it whenever it changes. */
		value: number | null;
		locale: string;
		onvalue: (value: number | null) => void;
		oninvalid?: (invalid: boolean) => void;
		/** Another description of the field, for example the range error of the pair. */
		describedby?: string;
	} = $props();

	// What the user typed; reset to the grouped amount whenever `value` changes.
	let text = $derived(formatRupiah(value, locale));
	const invalid = $derived(parseRupiah(text) === undefined);
	const hintId = $derived(`${id}-hint`);
	const errorId = $derived(`${id}-error`);

	function input(raw: string) {
		text = raw;
		const parsed = parseRupiah(raw);
		oninvalid?.(parsed === undefined);
		if (parsed !== undefined) onvalue(parsed);
	}

	function blur() {
		const parsed = parseRupiah(text);
		if (parsed !== undefined) text = formatRupiah(parsed, locale);
	}
</script>

<div class="flex min-w-0 flex-col gap-1.5">
	<label for={id} class="text-body-md text-on-surface-variant">{label}</label>
	<div class="relative">
		<!-- The IDR symbol Intl writes in that language, as on the job cards (audit publik-21). -->
		<span
			class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-body-md text-on-surface-variant"
			aria-hidden="true">{locale === 'en' ? 'IDR' : 'Rp'}</span
		>
		<Input
			{id}
			class="pl-12"
			inputmode="numeric"
			autocomplete="off"
			maxlength={24}
			aria-invalid={invalid}
			aria-describedby={[invalid ? errorId : hintId, describedby].filter(Boolean).join(' ')}
			value={text}
			oninput={(e) => input(e.currentTarget.value)}
			onblur={blur}
		/>
	</div>
	{#if invalid}
		<p id={errorId} class="text-body-sm text-destructive" role="alert">
			{m.search_salary_invalid()}
		</p>
	{:else}
		<p id={hintId} class="text-body-sm text-on-surface-variant">{m.search_salary_hint()}</p>
	{/if}
</div>
