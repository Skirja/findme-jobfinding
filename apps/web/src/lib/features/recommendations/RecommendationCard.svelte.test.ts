import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import type { Recommendation } from './types';

// public-22 (U7): the organization's name is printed on the recommendation card, so its logo is
// decorative (empty alt) and a screen reader reads the name once, like on the job card.
// TC-UX-701 (U7, phone widths; audit re-run seeker-08): the "Cocok NN%" badge has one place on
// every card, at the right of the title's first line, whatever the title's length.

vi.mock('$app/state', async () => {
	const fixture = await import('#lib/components/shell/app-shell.testing.svelte.js');
	return {
		page: fixture.fakePage,
		navigating: fixture.fakeNavigating,
		updated: { current: false, check: async () => false }
	};
});

const { default: RecommendationCard } = await import('./RecommendationCard.svelte');
const { default: Host } = await import('#lib/features/cms/Host.testing.svelte');

const LOGO =
	'data:image/svg+xml;utf8,<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"></svg>';

const rec = {
	id: '0192a3b4-0000-7000-8000-0000000000a1',
	match_score: 82,
	match_reasons: ['Keahlian cocok'],
	matched_skills: ['Go'],
	gap_skills: [],
	generated_at: '2026-11-20T08:00:00Z',
	job: {
		id: '0192a3b4-0000-7000-8000-000000000001',
		slug: 'lowongan-1',
		title: 'Lowongan 1',
		organization: {
			id: 'o1',
			name: 'PT Contoh',
			slug: 'pt-contoh',
			logo_url: LOGO,
			verified: false,
			type: 'company'
		},
		employment_type: 'internship',
		experience_level: 'internship',
		location_city: null,
		location_province: null,
		is_remote: true,
		salary_min: null,
		salary_max: null,
		status: 'active',
		visibility: 'public'
	}
} as unknown as Recommendation;

describe('public-22 recommendation card logo', () => {
	it('public-22 the logo has an empty alt because the organization name is shown', async () => {
		const { container } = await render(Host, {
			props: { component: RecommendationCard, props: { rec, onDismiss: () => {} } }
		});
		const img = container.querySelector('img');
		expect(img).not.toBeNull();
		expect(img!.getAttribute('alt')).toBe('');
		expect(container.textContent).toContain('PT Contoh');
	});
});

describe('TC-UX-701 match badge position', () => {
	it('TC-UX-701 the badge sits at the top right for a short and a long title alike', async () => {
		await page.viewport(390, 844);
		const titles = ['Data Analyst Intern', 'Digital Marketing Specialist Intern (Social Media)'];
		for (const title of titles) {
			const host = document.createElement('div');
			host.style.width = '358px';
			document.body.append(host);
			await render(Host, {
				target: host,
				props: {
					component: RecommendationCard,
					props: { rec: { ...rec, job: { ...rec.job, title } }, onDismiss: () => {} }
				}
			});
			const link = host.querySelector('[data-testid="rec-title"]')!.getBoundingClientRect();
			const badge = host
				.querySelector('[data-testid="rec-score"]')!
				.parentElement!.getBoundingClientRect();
			const column = host
				.querySelector('[data-testid="rec-title"]')!
				.parentElement!.getBoundingClientRect();
			expect(Math.round(badge.right), title).toBe(Math.round(column.right));
			expect(Math.abs(badge.top - link.top), title).toBeLessThanOrEqual(4);
			expect(badge.left, title).toBeGreaterThan(link.left);
			host.remove();
		}
	});
});
