import { describe, expect, it, vi } from 'vitest';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { MyJob } from '#lib/features/jobs-manage/types.js';

// TC-JOB-362 (web, U5 employer-22): the invitation names the job well enough to pick the right
// one: the options are grouped by city (remote and unset places have their own group) and keep
// the plain title as their label; the chosen job shows its title, city and status.

vi.mock('./queries', () => ({
	createInvite: () => ({ mutateAsync: vi.fn(), isPending: false })
}));

const { default: Providers } = await import('#lib/features/applications/Providers.testing.svelte');
const { default: InviteForm } = await import('./InviteForm.svelte');
const { m } = await import('#lib/paraglide/messages.js');

function job(over: Partial<MyJob>): MyJob {
	return {
		id: '0192a3b4-0000-7000-8000-000000000001',
		slug: 'data-analyst-intern',
		title: 'Data Analyst Intern',
		status: 'active',
		moderation_status: 'approved',
		visibility: 'public',
		employment_type: 'internship',
		experience_level: 'internship',
		location_city: 'Jakarta Selatan',
		is_remote: false,
		is_featured: false,
		is_sponsored: false,
		application_deadline: null,
		view_count: 0,
		application_count: 0,
		posted_at: '2026-11-01T00:00:00Z',
		...over
	} as MyJob;
}

const jobs = [
	job({}),
	job({
		id: '0192a3b4-0000-7000-8000-000000000002',
		title: 'Backend Intern',
		location_city: null,
		is_remote: true
	}),
	job({
		id: '0192a3b4-0000-7000-8000-000000000003',
		title: 'Data Analyst Intern',
		location_city: 'Bandung'
	})
];

function show() {
	render(Providers, {
		props: {
			component: InviteForm,
			props: { userId: '0192a3b4-0000-7000-8000-000000000101', jobs, onInvited: vi.fn() }
		}
	});
	return browser.getByTestId('invite-job');
}

describe('TC-JOB-362 invite job choice (employer-22)', () => {
	it('TC-JOB-362 groups the jobs by place and keeps the title as the option label', async () => {
		const select = show();
		await expect.element(select).toBeVisible();
		const el = select.element() as HTMLSelectElement;
		const groups = [...el.querySelectorAll('optgroup')].map((g) => ({
			label: g.label,
			options: [...g.querySelectorAll('option')].map((o) => o.label)
		}));
		expect(groups).toEqual(
			expect.arrayContaining([
				{ label: 'Jakarta Selatan', options: ['Data Analyst Intern'] },
				{ label: 'Bandung', options: ['Data Analyst Intern'] },
				{ label: m.jobs_remote(), options: ['Backend Intern'] }
			])
		);
		expect(browser.getByTestId('invite-job-summary').elements()).toHaveLength(0);
	});

	it('TC-JOB-362 shows the title, city and status of the chosen job', async () => {
		const select = show();
		await select.selectOptions('0192a3b4-0000-7000-8000-000000000003');
		const summary = browser.getByTestId('invite-job-summary');
		await expect.element(summary).toBeVisible();
		await expect.element(summary).toHaveTextContent('Data Analyst Intern');
		await expect.element(summary).toHaveTextContent('Bandung');
		await expect.element(summary).toHaveTextContent(m.jobs_status_active());

		await select.selectOptions('0192a3b4-0000-7000-8000-000000000002');
		await expect.element(summary).toHaveTextContent('Backend Intern');
		await expect.element(summary).toHaveTextContent(m.jobs_remote());
	});
});
