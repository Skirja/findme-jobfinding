import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { ApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';
import ConfirmAction from './ConfirmAction.svelte';

// TC-UX-109 (U1, T4, audit H-06/H-08): one confirmation dialog for destructive actions. It names
// the object being acted on, always offers "Batal", marks the destructive variant, and never puts
// the initial focus on the destructive button.

const base = {
	open: true,
	title: 'Hapus CV?',
	description: 'CV yang dihapus tidak bisa dikembalikan.',
	objectName: 'CV_Rani_2026.pdf',
	confirmLabel: 'Hapus CV'
};

describe('TC-UX-109 ConfirmAction', () => {
	it('TC-UX-109 names the object and always offers Batal', async () => {
		await render(ConfirmAction, { ...base, onconfirm: () => {} });
		const dialog = page.getByRole('dialog', { name: 'Hapus CV?' });
		await expect.element(dialog).toBeVisible();
		await expect.element(dialog).toHaveTextContent('CV_Rani_2026.pdf');
		await expect.element(dialog).toHaveTextContent('CV yang dihapus tidak bisa dikembalikan.');
		await expect.element(dialog.getByRole('button', { name: m.common_cancel() })).toBeVisible();
		await expect.element(dialog.getByRole('button', { name: 'Hapus CV' })).toBeVisible();
	});

	it('TC-UX-109 focuses Batal first, never the destructive action', async () => {
		await render(ConfirmAction, { ...base, variant: 'destructive', onconfirm: () => {} });
		const cancel = page.getByRole('button', { name: m.common_cancel() });
		await expect.element(cancel).toHaveFocus();
		const confirm = page.getByRole('button', { name: 'Hapus CV' });
		await expect.element(confirm).toHaveAttribute('data-variant', 'destructive');
		await expect.element(confirm).not.toHaveFocus();
	});

	it('TC-UX-109 the default variant is not destructive', async () => {
		await render(ConfirmAction, { ...base, confirmLabel: 'Arsipkan', onconfirm: () => {} });
		await expect
			.element(page.getByRole('button', { name: 'Arsipkan' }))
			.toHaveAttribute('data-variant', 'default');
	});

	it('TC-UX-109 Batal closes without running the action', async () => {
		let calls = 0;
		await render(ConfirmAction, { ...base, onconfirm: () => calls++ });
		await page.getByRole('button', { name: m.common_cancel() }).click();
		await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
		expect(calls).toBe(0);
	});

	it('TC-UX-109 confirming runs the action, shows the pending label and closes', async () => {
		let release: () => void = () => {};
		let calls = 0;
		await render(ConfirmAction, {
			...base,
			pendingLabel: m.common_deleting(),
			onconfirm: () => {
				calls++;
				return new Promise<void>((resolve) => (release = resolve));
			}
		});
		await page.getByRole('button', { name: 'Hapus CV' }).click();
		const pending = page.getByRole('button', { name: m.common_deleting() });
		await expect.element(pending).toBeDisabled();
		await expect.element(page.getByRole('button', { name: m.common_cancel() })).toBeDisabled();
		release();
		await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
		expect(calls).toBe(1);
	});

	it('TC-UX-109 a failed action keeps the dialog open with a humane message', async () => {
		const leak = 'pq: foreign key violation';
		await render(ConfirmAction, {
			...base,
			onconfirm: () =>
				Promise.reject(new ApiError({ status: 409, code: 'INVALID_STATE', message: leak }))
		});
		await page.getByRole('button', { name: 'Hapus CV' }).click();
		const dialog = page.getByRole('dialog', { name: 'Hapus CV?' });
		await expect.element(dialog.getByRole('alert')).toHaveTextContent(m.state_error_conflict());
		expect(dialog.element().textContent).not.toContain(leak);
		await expect.element(dialog.getByRole('button', { name: 'Hapus CV' })).toBeEnabled();
	});

	it('TC-UX-109 focus returns to Batal after a failed action, never to the page body', async () => {
		await render(ConfirmAction, {
			...base,
			onconfirm: () => Promise.reject(new ApiError({ status: 500, code: 'INTERNAL', message: 'x' }))
		});
		await page.getByRole('button', { name: 'Hapus CV' }).click();
		const dialog = page.getByRole('dialog', { name: 'Hapus CV?' });
		await expect.element(dialog.getByRole('alert')).toBeVisible();
		await expect.element(dialog.getByRole('button', { name: m.common_cancel() })).toHaveFocus();
	});
});
