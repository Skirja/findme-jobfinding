/**
 * Salary amounts as people type them (design doc §B.4, audit public-07): whole rupiah, written
 * plain ("5000000") or with thousands grouped by a dot, comma or space ("5.000.000",
 * "5,000,000"), optionally after "Rp" or "IDR". The filter and the API only ever see integers.
 */

/** The contract's salary is a bigint of IDR; 15 digits stay a safe JavaScript integer. */
const MAX_DIGITS = 15;
/**
 * The largest amount a salary field takes (15 digits). The URL filters use the same bound, so a
 * link never applies an amount the field would show as invalid.
 */
export const MAX_RUPIAH = 999_999_999_999_999;
const PLAIN = /^\d+$/;
/** Groups of three after one to three digits, all split by the same separator. */
const GROUPED = /^\d{1,3}([. ,])\d{3}(?:\1\d{3})*$/;
const PREFIX = /^(?:rp\.?|idr)\s*/i;

/**
 * The amount in `raw`: a number, `null` for an empty field, or `undefined` when the text is not a
 * whole rupiah amount (letters, decimals, a sign, misplaced separators, too many digits).
 */
export function parseRupiah(raw: string): number | null | undefined {
	const text = raw.replace(/\s+/g, ' ').trim().replace(PREFIX, '').trim();
	if (text === '') return null;
	if (!PLAIN.test(text) && !GROUPED.test(text)) return undefined;
	const digits = text.replace(/[. ,]/g, '');
	if (digits.length > MAX_DIGITS) return undefined;
	return Number(digits);
}

/** `value` grouped the way the UI language writes it ("5.000.000" or "5,000,000"); "" for none. */
export function formatRupiah(value: number | null, locale: string): string {
	if (value === null) return '';
	return new Intl.NumberFormat(locale === 'en' ? 'en-US' : 'id-ID', {
		maximumFractionDigits: 0
	}).format(value);
}
