import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import Host from './PlanCards.testing.svelte';
import type { Plan } from './types';

// TC-UX-701 (U7 polish, employer-pro-04): a plan card whose actions snippet renders nothing,
// the live plan on the billing page, draws no empty footer band.

const plan = (id: string, name: string, slug: string): Plan => ({
	id,
	name,
	slug,
	price_idr: 299000,
	duration_days: 30,
	post_limit: 5,
	is_featured_allowed: false,
	is_sponsored_allowed: false,
	has_analytics: true,
	has_talent_pool: false,
	features: []
});

describe('TC-UX-701 plan card footer', () => {
	it('TC-UX-701 the active plan card shows no empty footer band', async () => {
		render(Host, {
			props: {
				plans: [
					plan('0192a3b4-0000-7000-8000-000000000001', 'Starter', 'starter'),
					plan('0192a3b4-0000-7000-8000-000000000002', 'Pro', 'pro')
				],
				currentSlug: 'pro'
			}
		});
		await expect.element(page.getByRole('button', { name: 'Berlangganan' })).toBeVisible();
		const footers = [...document.querySelectorAll<HTMLElement>('[data-slot="card-footer"]')];
		expect(footers).toHaveLength(2);
		const shown = footers.map((f) => f.getBoundingClientRect().height > 0);
		expect(shown).toEqual([true, false]);
	});
});
