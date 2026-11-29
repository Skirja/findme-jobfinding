import { describe, expect, it, vi } from 'vitest';
import { userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { m } from '#lib/paraglide/messages.js';
import SalaryField from './SalaryField.svelte';

// TC-UX-305 (U3, design doc §B.4, audit public-07): the salary field takes "5.000.000" as typed,
// hands the filter the integer 5000000, shows the amount grouped once the field is left, and
// says so (inline, linked to the field) when the text is not an amount, keeping what was typed.

async function setup(value: number | null = null) {
	const onvalue = vi.fn();
	const oninvalid = vi.fn();
	const screen = await render(SalaryField, {
		id: 'salary-min',
		label: m.search_salary_min(),
		value,
		locale: 'id',
		onvalue,
		oninvalid
	});
	return { screen, onvalue, oninvalid };
}

describe('TC-UX-305 SalaryField', () => {
	it('TC-UX-305 "5.000.000" sets the filter to 5000000 and stays as typed', async () => {
		const { screen, onvalue } = await setup();
		const input = screen.getByLabelText(m.search_salary_min());
		await input.fill('5.000.000');
		expect(onvalue).toHaveBeenLastCalledWith(5_000_000);
		await expect.element(input).toHaveValue('5.000.000');
		await expect.element(input).not.toHaveAttribute('aria-invalid', 'true');
	});

	it('TC-UX-305 plain digits are grouped once the field is left', async () => {
		const { screen, onvalue } = await setup();
		const input = screen.getByLabelText(m.search_salary_min());
		await input.fill('7500000');
		await userEvent.tab();
		await expect.element(input).toHaveValue('7.500.000');
		expect(onvalue).toHaveBeenLastCalledWith(7_500_000);
	});

	it('TC-UX-305 a stored amount is shown grouped', async () => {
		const { screen } = await setup(3_000_000);
		await expect.element(screen.getByLabelText(m.search_salary_min())).toHaveValue('3.000.000');
	});

	it('TC-UX-305 text that is not an amount is reported and kept, not dropped', async () => {
		const { screen, oninvalid } = await setup(3_000_000);
		const input = screen.getByLabelText(m.search_salary_min());
		await input.fill('lima juta');
		await userEvent.tab();
		await expect.element(input).toHaveValue('lima juta');
		await expect.element(input).toHaveAttribute('aria-invalid', 'true');
		await expect
			.element(input)
			.toHaveAccessibleDescription(expect.stringContaining(m.search_salary_invalid()));
		expect(oninvalid).toHaveBeenLastCalledWith(true);
		await input.fill('4.000.000');
		expect(oninvalid).toHaveBeenLastCalledWith(false);
		await expect.element(input).not.toHaveAttribute('aria-invalid', 'true');
	});

	it('TC-UX-305 clearing the field removes the amount', async () => {
		const { screen, onvalue } = await setup(3_000_000);
		await screen.getByLabelText(m.search_salary_min()).fill('');
		expect(onvalue).toHaveBeenLastCalledWith(null);
	});

	it('TC-UX-305 the field explains the format', async () => {
		const { screen } = await setup();
		await expect
			.element(screen.getByLabelText(m.search_salary_min()))
			.toHaveAccessibleDescription(expect.stringContaining(m.search_salary_hint()));
	});
});

// TC-UX-305 (audit publik-21): the currency in front of the amount follows the UI language like
// the "Monthly salary (IDR)" heading and the job cards ("Rp" in id, "IDR" in en), and the
// amount never runs under it.
describe('TC-UX-305 SalaryField currency prefix', () => {
	for (const [locale, prefix] of [
		['id', 'Rp'],
		['en', 'IDR']
	] as const) {
		it(`TC-UX-305 the prefix reads "${prefix}" in ${locale} and stays clear of the amount`, async () => {
			const screen = await render(SalaryField, {
				id: `salary-${locale}`,
				label: m.search_salary_min(),
				value: 5_000_000,
				locale,
				onvalue: vi.fn()
			});
			const input = screen.getByLabelText(m.search_salary_min()).element() as HTMLInputElement;
			const span = input.parentElement!.querySelector('span[aria-hidden="true"]')!;
			expect(span.textContent?.trim()).toBe(prefix);
			const textStart =
				input.getBoundingClientRect().left + parseFloat(getComputedStyle(input).paddingLeft);
			expect(span.getBoundingClientRect().right).toBeLessThan(textStart);
		});
	}
});
