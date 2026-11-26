import { describe, expect, it } from 'vitest';
import id from '../../../../messages/id.json';
import { m } from '#lib/paraglide/messages.js';

// TC-UX-511 (U5, employer-17, employer-18, glossary-id.md §2 and §5): the employer billing and
// analytics copy names the quota with the glossary terms ("kuota posting", "kredit posting"),
// never "kredit lowongan", and its English counts use plural variants, so no "1 credits".

const en = { locale: 'en' } as const;

describe('TC-UX-511 employer copy follows the glossary', () => {
	it('TC-UX-511 billing id copy says "kredit posting" / "kuota posting", never "kredit lowongan"', () => {
		const billing = Object.entries(id as Record<string, unknown>)
			.filter(([k]) => k.startsWith('billing_'))
			.filter(([, v]) => JSON.stringify(v).toLowerCase().includes('kredit lowongan'))
			.map(([k]) => k);
		expect(billing).toEqual([]);
		expect(m.billing_credits_title({}, { locale: 'id' })).toBe('Kredit posting');
		expect(m.billing_usage_remaining({ count: 3 }, { locale: 'id' })).toContain('kuota posting');
	});

	it('TC-UX-511 en counts of one read in the singular', () => {
		expect(m.billing_usage_remaining({ count: 1 }, en)).toBe('1 job post left this period.');
		expect(m.billing_usage_remaining({ count: 2 }, en)).toBe('2 job posts left this period.');
		expect(m.billing_invoice_for_credits({ count: 1 }, en)).toBe('1 job post credit');
		expect(m.billing_invoice_for_credits({ count: 3 }, en)).toBe('3 job post credits');
		expect(m.billing_result_paid_credits({ count: 1 }, en)).toBe(
			'1 job post credit is ready to use.'
		);
		expect(m.billing_credits_row({ quantity: 1, remaining: 1 }, en)).toBe('1 credit · 1 left');
		expect(m.billing_credits_row({ quantity: 5, remaining: 2 }, en)).toBe('5 credits · 2 left');
		expect(m.analytics_days({ value: '1', count: 1 }, en)).toBe('1 day');
		expect(m.analytics_days({ value: '2.5', count: 2.5 }, en)).toBe('2.5 days');
	});

	it('TC-UX-511 plan cards and employer rate limits read in the singular for one', () => {
		expect(m.billing_feature_posts({ count: 1, days: 1 }, en)).toBe('1 job post per 1 day');
		expect(m.billing_feature_posts({ count: 1, days: 30 }, en)).toBe('1 job post per 30 days');
		expect(m.billing_feature_posts({ count: 5, days: 1 }, en)).toBe('5 job posts per 1 day');
		expect(m.billing_feature_posts({ count: 5, days: 30 }, en)).toBe('5 job posts per 30 days');
		expect(m.billing_plan_period({ days: 1 }, en)).toBe('/ 1 day');
		expect(m.billing_plan_period({ days: 30 }, en)).toBe('/ 30 days');
		for (const msg of [
			m.jobs_err_rate_limited,
			m.apps_err_rate_limited,
			m.billing_err_rate_limited,
			m.org_err_rate_limited,
			m.talent_err_rate_limited
		]) {
			expect(msg({ seconds: 1 }, en)).toMatch(/in 1 second\.$/);
			expect(msg({ seconds: 2 }, en)).toMatch(/in 2 seconds\.$/);
		}
	});
});
