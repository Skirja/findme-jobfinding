<script lang="ts">
	import type { HTMLInputAttributes } from 'svelte/elements';
	import { Input } from '#lib/components/ui/input/index.js';
	import { formatRupiah, parseRupiah } from '#lib/features/job-search/salary.js';
	import { getLocale } from '#lib/paraglide/runtime.js';

	/**
	 * A salary amount of the job editor (employer-08): typed plain or grouped ("5000000",
	 * "5.000.000", "Rp 5.000.000"), shown grouped the way the UI language writes it once the field
	 * is left, with the currency ("Rp" for IDR, else its code) in front. Text that is not a whole
	 * amount stays on screen and reaches the form as NaN, which the schema reports as a field
	 * error. The control props of `Form.Control` (id, name, aria-*) are spread onto the input.
	 */
	let {
		value,
		currency,
		onvalue,
		...rest
	}: Omit<HTMLInputAttributes, 'value' | 'type' | 'files'> & {
		value: number | null;
		currency: string;
		onvalue: (value: number | null) => void;
	} = $props();

	const locale = getLocale();
	const prefix = $derived(currency === 'IDR' ? 'Rp' : currency);
	// The text while the field is being edited; once left with an amount, the grouped value shows.
	let draft = $state<string | null>(null);
	const text = $derived(draft ?? (Number.isNaN(value) ? '' : formatRupiah(value, locale)));

	function input(raw: string) {
		draft = raw;
		const parsed = parseRupiah(raw);
		onvalue(parsed === undefined ? Number.NaN : parsed);
	}

	function blur() {
		if (draft !== null && parseRupiah(draft) !== undefined) draft = null;
	}
</script>

<div class="relative">
	<span
		class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-body-md text-on-surface-variant"
		aria-hidden="true">{prefix}</span
	>
	<Input
		{...rest}
		type="text"
		class="pl-12"
		inputmode="numeric"
		autocomplete="off"
		maxlength={24}
		value={text}
		oninput={(e) => input(e.currentTarget.value)}
		onblur={blur}
	/>
</div>
