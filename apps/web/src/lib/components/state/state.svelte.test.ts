import { createRawSnippet } from 'svelte';
import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { ApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';
import Empty from './Empty.svelte';
import ErrorState from './ErrorState.svelte';
import Forbidden from './Forbidden.svelte';
import Loading from './Loading.svelte';

// TC-UX-105 (U1, T15, audit design-system-14): state components sit inside pages that already
// have an h1, so their heading is h2 by default, h3 inside a section, and h1 only when the state
// is the whole page. TC-UX-106: ErrorState never renders the server's message.

function headingLevel(el: Element | null): number {
	expect(el).not.toBeNull();
	return Number(el?.tagName.slice(1));
}

describe('TC-UX-105 state component heading levels', () => {
	it('TC-UX-105 Empty is an h2 by default and an h3 on request', async () => {
		const first = await render(Empty, { title: 'Belum ada lowongan' });
		const h = first.getByRole('heading', { name: 'Belum ada lowongan' });
		await expect.element(h).toBeVisible();
		expect(headingLevel(h.element())).toBe(2);

		const second = await render(Empty, { title: 'Belum ada CV', headingLevel: 3 });
		expect(headingLevel(second.getByRole('heading', { name: 'Belum ada CV' }).element())).toBe(3);
	});

	it('TC-UX-105 Empty keeps its description, action and optional illustration', async () => {
		const screen = await render(Empty, {
			title: 'Kosong',
			description: 'Belum ada data di sini.',
			action: createRawSnippet(() => ({ render: () => '<a href="/jobs">Cari lowongan</a>' })),
			illustration: createRawSnippet(() => ({
				render: () => '<svg data-testid="art" aria-hidden="true"></svg>'
			}))
		});
		await expect.element(screen.getByText('Belum ada data di sini.')).toBeVisible();
		await expect.element(screen.getByRole('link', { name: 'Cari lowongan' })).toBeVisible();
		await expect.element(screen.getByTestId('art')).toBeInTheDocument();
	});

	it('TC-UX-105 ErrorState is an h2 by default and an h3 on request', async () => {
		const first = await render(ErrorState, {});
		expect(
			headingLevel(first.getByRole('heading', { name: m.state_error_title() }).element())
		).toBe(2);

		const second = await render(ErrorState, { title: 'Gagal memuat CV', headingLevel: 3 });
		expect(headingLevel(second.getByRole('heading', { name: 'Gagal memuat CV' }).element())).toBe(
			3
		);
	});

	it('TC-UX-105 Empty and ErrorState become the h1 when they are the whole page', async () => {
		const empty = await render(Empty, { title: 'Halaman tidak ditemukan', headingLevel: 1 });
		expect(
			headingLevel(empty.getByRole('heading', { name: 'Halaman tidak ditemukan' }).element())
		).toBe(1);
		empty.unmount();

		const error = await render(ErrorState, { headingLevel: 1 });
		expect(
			headingLevel(error.getByRole('heading', { name: m.state_error_title() }).element())
		).toBe(1);
	});

	it('TC-UX-105 Forbidden is an h2 unless it is the page heading', async () => {
		const inline = await render(Forbidden, {});
		const h2 = inline.getByRole('heading', { name: m.state_forbidden_title() });
		await expect.element(h2).toBeVisible();
		expect(headingLevel(h2.element())).toBe(2);
		inline.unmount();

		const page = await render(Forbidden, { asPageHeading: true });
		expect(
			headingLevel(page.getByRole('heading', { name: m.state_forbidden_title() }).element())
		).toBe(1);
	});
});

describe('TC-UX-105 content-shaped loading skeletons', () => {
	it('TC-UX-105 Loading announces its label and is busy only while loading', async () => {
		const screen = await render(Loading, { label: 'Memuat lowongan…' });
		await expect.element(screen.getByRole('status')).toHaveTextContent('Memuat lowongan…');
		expect(screen.container.querySelector('[aria-busy="true"]')).not.toBeNull();

		await screen.rerender({ label: 'Memuat lowongan…', loading: false });
		expect(screen.container.querySelector('[aria-busy="true"]')).toBeNull();
		expect(screen.container.querySelector('[role="status"]')).toBeNull();
	});

	it('TC-UX-105 Loading keeps the old rows API as line skeletons', async () => {
		const screen = await render(Loading, { rows: 4 });
		expect(screen.container.querySelectorAll('[data-skeleton="line"]')).toHaveLength(4);
	});

	for (const variant of ['list', 'card', 'detail', 'table'] as const) {
		it(`TC-UX-105 Loading variant "${variant}" draws that content shape`, async () => {
			const screen = await render(Loading, { variant, rows: 3 });
			const root = screen.container.querySelector(`[data-loading-variant="${variant}"]`);
			expect(root).not.toBeNull();
			// The shapes are decoration: assistive tech hears the label only.
			expect(
				root?.querySelector('[data-skeleton]')?.closest('[aria-hidden="true"]')
			).not.toBeNull();
			await expect.element(screen.getByRole('status')).toHaveTextContent(m.state_loading());
		});
	}
});

describe('TC-UX-106 ErrorState never shows the server message', () => {
	const leak = 'pq: relation "jobs" does not exist (SQLSTATE 42P01)';

	it('TC-UX-106 a 5xx shows the humane server message only', async () => {
		const error = new ApiError({ status: 500, code: 'INTERNAL_ERROR', message: leak });
		const screen = await render(ErrorState, { error });
		await expect.element(screen.getByText(m.state_error_server())).toBeVisible();
		expect(screen.container.textContent).not.toContain(leak);
	});

	it('TC-UX-106 a 4xx with a server message still shows the mapped text', async () => {
		const error = new ApiError({ status: 404, code: 'NOT_FOUND', message: leak });
		const screen = await render(ErrorState, { error });
		await expect.element(screen.getByText(m.state_error_not_found())).toBeVisible();
		expect(screen.container.textContent).not.toContain(leak);
	});

	it('TC-UX-106 a raw exception shows the generic message', async () => {
		const screen = await render(ErrorState, { error: new Error(leak) });
		await expect.element(screen.getByText(m.state_error_body())).toBeVisible();
		expect(screen.container.textContent).not.toContain(leak);
	});

	it('TC-UX-106 the retry button calls retry', async () => {
		let calls = 0;
		const screen = await render(ErrorState, { retry: () => calls++ });
		await screen.getByRole('button', { name: m.state_error_retry() }).click();
		expect(calls).toBe(1);
	});
});
