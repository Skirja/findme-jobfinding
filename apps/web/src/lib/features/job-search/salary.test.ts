import { describe, expect, it } from 'vitest';
import { emptyFilters, filtersSchema, parseFilters } from './params';
import { formatRupiah, parseRupiah } from './salary';

// TC-UX-305 (U3, design doc §B.4, audit public-07): the salary filter accepts amounts the way
// Indonesians write them ("5.000.000"), shows them grouped again, and the API still receives a
// plain integer. Text that is not an amount is reported, never silently dropped.

describe('TC-UX-305 salary amount parsing', () => {
	it('TC-UX-305 reads "5.000.000" as 5000000', () => {
		expect(parseRupiah('5.000.000')).toBe(5_000_000);
	});

	it('TC-UX-305 reads plain digits, a currency prefix and other group separators', () => {
		expect(parseRupiah('5000000')).toBe(5_000_000);
		expect(parseRupiah(' Rp 5.000.000 ')).toBe(5_000_000);
		expect(parseRupiah('Rp5.000.000')).toBe(5_000_000);
		expect(parseRupiah('IDR 5,000,000')).toBe(5_000_000);
		expect(parseRupiah('5 000 000')).toBe(5_000_000);
		expect(parseRupiah('750.000')).toBe(750_000);
		expect(parseRupiah('0')).toBe(0);
	});

	it('TC-UX-305 reads an empty field as no amount', () => {
		expect(parseRupiah('')).toBeNull();
		expect(parseRupiah('   ')).toBeNull();
		expect(parseRupiah('Rp')).toBeNull();
	});

	it('TC-UX-305 refuses text that is not a whole rupiah amount', () => {
		for (const raw of [
			'lima juta',
			'5.00.000',
			'5.000,50',
			'5.000.000,00',
			'-5000',
			'5.000.000.',
			'.5000',
			'1e6',
			'5.000,000',
			'9.999.999.999.999.999'
		]) {
			expect(parseRupiah(raw), raw).toBeUndefined();
		}
	});
});

describe('TC-UX-305 salary amount formatting', () => {
	it('TC-UX-305 groups thousands with a dot in Indonesian and a comma in English', () => {
		expect(formatRupiah(5_000_000, 'id')).toBe('5.000.000');
		expect(formatRupiah(5_000_000, 'en')).toBe('5,000,000');
		expect(formatRupiah(0, 'id')).toBe('0');
	});

	it('TC-UX-305 shows no amount as an empty field', () => {
		expect(formatRupiah(null, 'id')).toBe('');
	});

	it('TC-UX-305 reads back what it writes, in both languages', () => {
		for (const n of [0, 999, 1_000, 5_000_000, 12_345_678, 999_999_999_999_999]) {
			expect(parseRupiah(formatRupiah(n, 'id'))).toBe(n);
			expect(parseRupiah(formatRupiah(n, 'en'))).toBe(n);
		}
	});
});

describe('TC-UX-305 one salary bound for the URL and the field', () => {
	it('TC-UX-305 a URL amount the field cannot hold is dropped, so the field never shows an applied filter as invalid', () => {
		const tooLong = '1000000000000000'; // 16 digits
		expect(parseRupiah(tooLong)).toBeUndefined();
		const f = parseFilters(new URLSearchParams(`salary_min=${tooLong}&salary_max=${tooLong}`));
		expect(f.salary_min).toBeNull();
		expect(f.salary_max).toBeNull();
		expect(
			filtersSchema.safeParse({ ...emptyFilters(), salary_min: Number(tooLong) }).success
		).toBe(false);
	});

	it('TC-UX-305 the largest amount the field holds round-trips through the URL', () => {
		const max = '999999999999999'; // 15 digits
		expect(parseRupiah(max)).toBe(999_999_999_999_999);
		expect(parseFilters(new URLSearchParams(`salary_min=${max}`)).salary_min).toBe(
			999_999_999_999_999
		);
		expect(parseRupiah(formatRupiah(999_999_999_999_999, 'id'))).toBe(999_999_999_999_999);
	});
});
