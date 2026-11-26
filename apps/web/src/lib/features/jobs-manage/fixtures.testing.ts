// Test-only data for the jobs-manage specs (TC-UX-503…TC-UX-506). Never import it from app code.
import type { Job, MyJob, PublishEntitlements } from './types';

export const ORG_ID = '0192a3b4-0000-7000-8000-0000000000f1';

/** A job of the caller's organization as `GET /jobs/{id}` returns it. */
export function jobFixture(over: Partial<Job> = {}): Job {
	return {
		id: '0192a3b4-0000-7000-8000-0000000000b1',
		organization_id: ORG_ID,
		slug: 'frontend-intern',
		title: 'Frontend Intern',
		description: 'Membangun antarmuka web dengan Svelte bersama tim produk setiap minggu.',
		requirements: null,
		employment_type: 'internship',
		experience_level: 'internship',
		location_city: 'Jakarta',
		location_province: null,
		is_remote: false,
		salary_min: null,
		salary_max: null,
		currency: 'IDR',
		duration_months: null,
		start_date: null,
		application_deadline: null,
		experience_years_min: 0,
		visibility: 'public',
		audience_organization_id: null,
		category: null,
		required_skills: [],
		nice_to_have_skills: [],
		is_featured: false,
		is_sponsored: false,
		status: 'draft',
		moderation_status: 'approved',
		view_count: 0,
		application_count: 0,
		posted_at: null,
		closed_at: null,
		created_at: '2026-11-20T08:00:00Z',
		updated_at: '2026-11-20T08:00:00Z',
		...over
	} as Job;
}

/** A row of `GET /jobs/my`. */
export function myJobFixture(n: number, over: Partial<MyJob> = {}): MyJob {
	return {
		id: `0192a3b4-0000-7000-8000-00000000000${n}`,
		slug: `lowongan-${n}`,
		title: `Lowongan ${n}`,
		status: 'active',
		moderation_status: 'approved',
		visibility: 'public',
		employment_type: 'internship',
		experience_level: 'internship',
		location_city: 'Bandung',
		is_remote: false,
		is_featured: false,
		is_sponsored: false,
		application_deadline: null,
		view_count: 3,
		application_count: 1,
		posted_at: '2026-11-10T08:00:00Z',
		closed_at: null,
		created_at: '2026-11-09T08:00:00Z',
		updated_at: '2026-11-10T08:00:00Z',
		...over
	} as MyJob;
}

/** The caller's organization (`GET /organizations/me`), as the editor needs it. */
export const orgFixture = {
	id: ORG_ID,
	type: 'company' as const,
	name: 'PT Contoh',
	slug: 'pt-contoh',
	logo_url: null,
	verification_status: 'verified' as const
};

export function entitlementsFixture(over: Partial<PublishEntitlements> = {}): PublishEntitlements {
	return {
		plan_name: 'Starter',
		trial: false,
		valid_until: null,
		unlimited_posts: false,
		subscription_posts_remaining: 2,
		post_credits_remaining: 0,
		featured: false,
		sponsored: false,
		...over
	};
}
