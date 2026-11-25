import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { m } from '#lib/paraglide/messages.js';
import NativeSelect from './NativeSelect.svelte';
import SubmitError from './SubmitError.svelte';
import { fieldClass, selectClass } from './field';

// TC-UX-111 (U1, T9, audit auth-comms-19): a failed submit is summarised next to the submit
// button as an alert, focused and scrolled into view, with links to the fields to fix. The shared
// field classes and NativeSelect replace the per-feature `selectClass`.

describe('TC-UX-111 SubmitError', () => {
	it('TC-UX-111 renders nothing when there is nothing to report', async () => {
		const screen = await render(SubmitError, { message: null });
		expect(screen.container.querySelector('[role="alert"]')).toBeNull();
	});

	it('TC-UX-111 shows the message as a focused alert', async () => {
		const screen = await render(SubmitError, { message: 'Gagal menyimpan. Coba lagi.' });
		const alert = screen.getByRole('alert');
		await expect.element(alert).toHaveTextContent('Gagal menyimpan. Coba lagi.');
		await expect.element(alert).toHaveFocus();
	});

	it('TC-UX-111 lists the fields to fix and each link focuses its field', async () => {
		const input = document.createElement('input');
		input.id = 'email';
		document.body.append(input);
		try {
			const screen = await render(SubmitError, {
				fields: [
					{ id: 'email', label: 'Email', message: 'Format email tidak valid' },
					{ id: 'name', label: 'Nama' }
				]
			});
			const alert = screen.getByRole('alert');
			await expect.element(alert).toHaveTextContent(m.common_submit_error_title());
			const link = alert.getByRole('link', { name: /Email/ });
			await expect.element(link).toHaveTextContent('Format email tidak valid');
			await expect.element(alert.getByRole('link', { name: /Nama/ })).toBeVisible();
			await link.click();
			await expect.poll(() => document.activeElement).toBe(input);
		} finally {
			input.remove();
		}
	});

	it('TC-UX-111 moves focus again when a new error arrives', async () => {
		const screen = await render(SubmitError, { message: 'Pertama' });
		await expect.element(screen.getByRole('alert')).toHaveFocus();
		(document.activeElement as HTMLElement | null)?.blur();
		await screen.rerender({ message: 'Kedua' });
		await expect.element(screen.getByRole('alert')).toHaveFocus();
	});
});

describe('TC-UX-111 shared field styling', () => {
	it('TC-UX-111 the select class extends the field class', () => {
		for (const cls of fieldClass.split(' ')) expect(selectClass.split(' ')).toContain(cls);
	});

	it('TC-UX-111 NativeSelect renders options and binds the value', async () => {
		let chosen = '';
		await render(NativeSelect, {
			id: 'metric',
			'aria-label': 'Metrik',
			value: 'users',
			options: [
				{ value: 'users', label: 'Pengguna' },
				{ value: 'jobs', label: 'Lowongan' }
			],
			onchange: (e: Event) => (chosen = (e.currentTarget as HTMLSelectElement).value)
		});
		const select = page.getByRole('combobox', { name: 'Metrik' });
		await expect.element(select).toHaveValue('users');
		await select.selectOptions('jobs');
		await expect.element(select).toHaveValue('jobs');
		expect(chosen).toBe('jobs');
	});

	it('TC-UX-111 NativeSelect shows a placeholder option when asked', async () => {
		await render(NativeSelect, {
			'aria-label': 'Kota',
			value: '',
			placeholder: m.common_select_placeholder(),
			options: [{ value: 'bdg', label: 'Bandung' }]
		});
		const select = page.getByRole('combobox', { name: 'Kota' });
		await expect.element(select).toHaveValue('');
		await expect.element(select).toHaveTextContent(m.common_select_placeholder());
	});
});
