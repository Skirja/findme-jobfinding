import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { emptyFilters, parseFilters } from '#lib/features/job-search/params.js';
import { notificationTarget, notificationText } from '#lib/features/notifications/text.js';
import type { Notification } from '#lib/features/notifications/types.js';
import { m } from '#lib/paraglide/messages.js';
import { saveErrorMessage, searchErrorMessage } from './errors';
import { FREQUENCIES, fromSavedFilter, searchPath, suggestedName, toSavedFilter } from './filters';
import { filterSummary, frequencyLabel } from './labels';
import { savedSearchSchema } from './schemas';

const err = (code: string, status = 422) => new ApiError({ status, code, message: code });

// TC-JOB-354 (web): "save this search" keeps exactly the search page filters, without sort and
// page, in the `filter_params` shape of the contract (ADR-0021).
describe('toSavedFilter', () => {
	it('leaves out empty filters', () => {
		expect(toSavedFilter(emptyFilters())).toEqual({});
		expect(toSavedFilter({ ...emptyFilters(), sort: 'salary:desc', page: 4 })).toEqual({});
	});

	it('maps every filter of the search page', () => {
		const f = parseFilters(
			new URLSearchParams(
				'q=frontend&employment_type=internship&experience_level=entry_level&location_city=Jakarta' +
					'&location_province=DKI%20Jakarta&is_remote=false&salary_min=3000000&salary_max=5000000' +
					'&category_id=0192a3b4-0000-7000-8000-000000000001&experience_years_min=1'
			)
		);
		expect(toSavedFilter(f)).toEqual({
			q: 'frontend',
			employment_type: ['internship'],
			experience_level: ['entry_level'],
			location_city: 'Jakarta',
			location_province: 'DKI Jakarta',
			is_remote: false,
			salary_min: 3000000,
			salary_max: 5000000,
			category_id: '0192a3b4-0000-7000-8000-000000000001',
			experience_years_min: 1
		});
	});

	it('round-trips to the search page and its URL', () => {
		const saved = { q: 'svelte', employment_type: ['internship' as const], is_remote: true };
		expect(toSavedFilter(fromSavedFilter(saved))).toEqual(saved);
		expect(searchPath(saved)).toBe('/jobs?q=svelte&employment_type=internship&is_remote=true');
		expect(searchPath({})).toBe('/jobs');
	});

	it('suggests the keyword, else the place, as the name', () => {
		expect(suggestedName({ ...emptyFilters(), q: 'go', location_city: 'Bandung' })).toBe('go');
		expect(suggestedName({ ...emptyFilters(), location_city: 'Bandung' })).toBe('Bandung');
		expect(suggestedName(emptyFilters())).toBe('');
	});
});

// TC-JOB-354, TC-JOB-356 (web): the form mirrors SavedSearchCreate / SavedSearchUpdate.
describe('savedSearchSchema', () => {
	it('accepts a name and every frequency of the contract', () => {
		expect(FREQUENCIES).toEqual(['instant', 'daily', 'weekly', 'off']);
		for (const f of FREQUENCIES) {
			expect(savedSearchSchema.safeParse({ name: ' Magang ', alert_frequency: f }).data?.name).toBe(
				'Magang'
			);
		}
	});

	it('refuses a blank or long name and an unknown frequency', () => {
		expect(savedSearchSchema.safeParse({ name: '   ', alert_frequency: 'off' }).success).toBe(
			false
		);
		expect(
			savedSearchSchema.safeParse({ name: 'é'.repeat(101), alert_frequency: 'off' }).success
		).toBe(false);
		expect(
			savedSearchSchema.safeParse({ name: 'é'.repeat(100), alert_frequency: 'off' }).success
		).toBe(true);
		expect(savedSearchSchema.safeParse({ name: 'x', alert_frequency: 'hourly' }).success).toBe(
			false
		);
	});
});

describe('labels', () => {
	it('reads a filter and a frequency', () => {
		expect(filterSummary({}, 'id')).toBe(m.saved_sum_all());
		expect(filterSummary({ q: 'go', location_city: 'Bandung', is_remote: true }, 'id')).toContain(
			'Bandung'
		);
		expect(frequencyLabel('daily')).toBe(m.saved_freq_daily());
	});
});

// TC-JOB-351, TC-JOB-354 (web): server errors get a message of their own.
describe('errors', () => {
	it('words save and saved-search failures', () => {
		expect(saveErrorMessage(err('NOT_FOUND', 404))).toBe(m.saved_err_job_gone());
		expect(saveErrorMessage(err('ROLE_NOT_ALLOWED', 403))).toBe(m.saved_err_role());
		expect(searchErrorMessage(err('LIMIT_REACHED'))).toBe(m.saved_err_search_limit());
		expect(searchErrorMessage(err('NOT_FOUND', 404))).toBe(m.saved_err_search_gone());
		expect(searchErrorMessage(new Error('x'))).toBe(m.saved_err_generic());
	});
});

function alert(data: Record<string, unknown>): Notification {
	return {
		id: '0192a3b4-0000-7000-8000-000000000001',
		type: 'job_alert',
		title: 'Judul tersimpan',
		body: 'Isi tersimpan',
		data: { kind: 'job_alert', saved_search_name: 'Frontend', ...data },
		is_read: false,
		read_at: null,
		created_at: '2026-11-10T08:00:00Z'
	};
}

// TC-JOB-355 (web): a job alert reads in the UI language and opens the job or the searches.
describe('job alert notifications', () => {
	const one = { id: 'a', slug: 'frontend-intern-tech', title: 'Frontend Intern' };
	const two = { id: 'b', slug: 'ui-intern-tech', title: 'UI Intern' };

	it('renders the titles of the matching jobs', () => {
		const t = notificationText(alert({ jobs: [one, two] }));
		expect(t.title).toBe(m.notif_job_alert_title());
		expect(t.body).toContain('Frontend Intern, UI Intern');
		expect(notificationText(alert({ jobs: 'x' })).body).toBe('Isi tersimpan');
	});

	it('opens the job of a one-job alert, else the saved searches, for seekers only', () => {
		expect(notificationTarget(alert({ jobs: [one] }), 'seeker')).toBe('/jobs/frontend-intern-tech');
		expect(notificationTarget(alert({ jobs: [one, two] }), 'seeker')).toBe(
			'/seeker/saved/searches'
		);
		expect(notificationTarget(alert({ jobs: [{ ...one, slug: '../x' }] }), 'seeker')).toBe(
			'/seeker/saved/searches'
		);
		expect(notificationTarget(alert({ jobs: [one] }), 'employer')).toBeNull();
	});
});
