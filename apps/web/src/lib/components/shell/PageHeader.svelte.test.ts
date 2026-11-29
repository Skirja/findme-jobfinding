import { afterEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { createRawSnippet } from 'svelte';
import '../../../routes/layout.css';

// TC-UX-702 (U7 audit re-run, seeker-16): the header's secondary actions sit on one line at the
// right edge of the content column on a wide window, even when a long description fills the title
// column (the notification centre: two actions in a max-w-3xl column).

vi.mock('$app/paths', () => ({ resolve: (href: string) => href }));

const { default: PageHeader } = await import('./PageHeader.svelte');

const actions = createRawSnippet(() => ({
	render: () =>
		'<span style="display:contents"><button type="button" style="width:245px;height:40px">Tandai semua sudah dibaca</button><button type="button" style="width:190px;height:40px">Preferensi notifikasi</button></span>'
}));

afterEach(async () => {
	await page.viewport(1024, 768);
});

describe('TC-UX-702 page header actions', () => {
	it('TC-UX-702 the actions stay on one line, flush with the right edge, beside a long description', async () => {
		await page.viewport(1440, 900);
		const host = document.createElement('div');
		host.style.width = '768px';
		document.body.append(host);
		render(PageHeader, {
			target: host,
			props: {
				title: 'Notifikasi',
				description:
					'Kabar terbaru tentang akun, lamaran, dan organisasi kamu. · 1 belum dibaca dan beberapa kabar lain',
				actions
			}
		});
		const buttons = [...host.querySelectorAll('button')];
		expect(buttons).toHaveLength(2);
		const [first, second] = buttons.map((b) => b.getBoundingClientRect());
		const edge = host.getBoundingClientRect().right;
		expect(Math.round(second.top)).toBe(Math.round(first.top));
		expect(Math.round(second.right)).toBe(Math.round(edge));
		host.remove();
	});
});
