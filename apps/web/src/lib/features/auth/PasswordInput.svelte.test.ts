import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { m } from '#lib/paraglide/messages.js';
import PasswordFieldHarness from './PasswordFieldHarness.testing.svelte';

// TC-UX-308 (U3, audit auth-comms-05, design doc §B.15): the password field has a show/hide
// toggle (an icon button with a tooltip and aria-pressed) and a live checklist of the FR-102
// rules that follows what is typed.

const RULES = ['length', 'upper', 'digit', 'symbol'];
/** The checklist item of one rule (a keyed list item, so it stays the same element). */
function rule(id: string) {
	const item = document.querySelector(`li[data-rule="${id}"]`);
	if (!item) throw new Error(`no checklist item for ${id}`);
	return page.elementLocator(item);
}
const field = () => page.getByLabelText('Kata sandi', { exact: true });
const toggle = () => page.getByRole('button', { name: m.auth_password_show() });

describe('TC-UX-308 password visibility toggle', () => {
	it('TC-UX-308 starts hidden and the toggle shows and hides the password', async () => {
		render(PasswordFieldHarness, { checklist: false });
		await field().fill('Rahasia123!');
		await expect.element(field()).toHaveAttribute('type', 'password');
		await expect.element(toggle()).toHaveAttribute('aria-pressed', 'false');

		await toggle().click();
		await expect.element(field()).toHaveAttribute('type', 'text');
		await expect.element(toggle()).toHaveAttribute('aria-pressed', 'true');
		await expect.element(field()).toHaveValue('Rahasia123!');

		await toggle().click();
		await expect.element(field()).toHaveAttribute('type', 'password');
		await expect.element(toggle()).toHaveAttribute('aria-pressed', 'false');
	});

	it('TC-UX-308 the toggle is a plain button that never submits the form', async () => {
		render(PasswordFieldHarness, { checklist: false });
		await expect.element(toggle()).toHaveAttribute('type', 'button');
		await expect.element(toggle()).toHaveAttribute('aria-controls', 'password');
	});

	it('TC-UX-308 the toggle keeps the field the only match for its label', async () => {
		// The journeys fill `getByLabel('Kata sandi')` without `exact`: the toggle's name must
		// not contain the field label, or that locator would match two elements.
		render(PasswordFieldHarness, { checklist: false });
		await expect.element(toggle()).toBeVisible();
		expect(page.getByLabelText('Kata sandi').elements()).toHaveLength(1);
		expect(m.auth_password_show().toLowerCase()).not.toContain(m.auth_password().toLowerCase());
	});
});

describe('TC-UX-308 live strength checklist', () => {
	it('TC-UX-308 shows every rule as unmet before typing', async () => {
		render(PasswordFieldHarness);
		for (const id of RULES) {
			await expect.element(rule(id)).toHaveAttribute('data-met', 'false');
		}
		await expect.element(rule('length')).toHaveTextContent(m.auth_pw_rule_length());
		await expect.element(rule('length')).toHaveTextContent(m.auth_pw_rule_unmet());
	});

	it('TC-UX-308 follows what is typed, rule by rule', async () => {
		render(PasswordFieldHarness);

		await field().fill('abcdefgh');
		await expect.element(rule('length')).toHaveAttribute('data-met', 'true');
		await expect.element(rule('length')).toHaveTextContent(m.auth_pw_rule_met());
		await expect.element(rule('upper')).toHaveAttribute('data-met', 'false');

		await field().fill('Abcdefg1');
		await expect.element(rule('upper')).toHaveAttribute('data-met', 'true');
		await expect.element(rule('digit')).toHaveAttribute('data-met', 'true');
		await expect.element(rule('symbol')).toHaveAttribute('data-met', 'false');

		await field().fill('Abcdefg1!');
		for (const id of RULES) {
			await expect.element(rule(id)).toHaveAttribute('data-met', 'true');
		}

		await field().fill('Ab1!');
		await expect.element(rule('length')).toHaveAttribute('data-met', 'false');
	});
});
