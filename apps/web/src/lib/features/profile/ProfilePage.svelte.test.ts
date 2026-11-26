import '../../../routes/layout.css';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { SvelteURL } from 'svelte/reactivity';
import type { Profile } from './types';

// TC-UX-408 (U4, design §B.7, seeker-07, seeker-13): the profile page keeps its section anchors,
// shows the CV section right after the basics, has the section navigation, and after a CV upload
// returns to the page in `?next` (a same-origin path only).

const nav = vi.hoisted(() => ({ goto: vi.fn<(url: string) => Promise<void>>(async () => {}) }));

vi.mock('$app/navigation', () => ({
	afterNavigate: () => {},
	beforeNavigate: () => {},
	onNavigate: () => {},
	disableScrollHandling: () => {},
	goto: nav.goto,
	invalidate: vi.fn(async () => {}),
	invalidateAll: vi.fn(async () => {}),
	refreshAll: vi.fn(async () => {}),
	preloadCode: vi.fn(async () => {}),
	preloadData: vi.fn(async () => {}),
	pushState: vi.fn(),
	replaceState: vi.fn(),
	snapshot: {}
}));
vi.mock('$app/state', async () => {
	const fixture = await import('#lib/components/shell/app-shell.testing.svelte.js');
	return {
		page: fixture.fakePage,
		navigating: fixture.fakeNavigating,
		updated: { current: false, check: async () => false }
	};
});
vi.mock('svelte-sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));

const upload = vi.hoisted(() => ({
	isPending: false,
	mutateAsync: vi.fn<(v: unknown) => Promise<unknown>>(async () => ({}))
}));

vi.mock('./queries', () => {
	const query = (data: unknown) => ({
		data,
		isPending: false,
		isError: false,
		error: null,
		refetch: async () => {}
	});
	const idle = () => ({ isPending: false, mutateAsync: vi.fn(async () => ({})) });
	const profile = {
		id: 'p',
		user_id: 'u',
		full_name: 'Budi',
		phone: null,
		bio: null,
		location_city: null,
		location_province: null,
		avatar_url: null,
		headline: null,
		language: 'id',
		profile_completeness: 40,
		social_links: {},
		preferences: {},
		verified_campuses: [],
		created_at: '2026-11-09T00:00:00Z',
		updated_at: '2026-11-09T00:00:00Z'
	} as unknown as Profile;
	return {
		createProfileQuery: () => query(profile),
		createUpdateProfile: idle,
		createAvatarUpload: idle,
		createEducationsQuery: () => query([]),
		createSaveEducation: idle,
		createDeleteEducation: idle,
		createExperiencesQuery: () => query([]),
		createSaveExperience: idle,
		createDeleteExperience: idle,
		createPortfoliosQuery: () => query([]),
		createSavePortfolio: idle,
		createDeletePortfolio: idle,
		createSkillSearch: () => query([]),
		createUserSkillsQuery: () => query([]),
		createAddSkill: idle,
		createUpdateSkill: idle,
		createDeleteSkill: idle,
		createResumesQuery: () => query([]),
		createResumeUpload: () => upload,
		createSetPrimaryResume: idle,
		createRetryParse: idle,
		createDeleteResume: idle,
		createVideosQuery: () => query([]),
		createVideoUpload: idle,
		createDeleteVideo: idle
	};
});
vi.mock('#lib/features/assessments/queries.js', () => ({
	createBadgesQuery: () => ({
		data: [],
		isPending: false,
		isError: false,
		error: null,
		refetch: async () => {}
	})
}));

const { fakePage } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { default: ProfilePageHost } = await import('./ProfilePageHost.testing.svelte');
const { m } = await import('#lib/paraglide/messages.js');

const ORDER = [
	'basics',
	'resumes',
	'experiences',
	'educations',
	'skills',
	'badges',
	'portfolios',
	'video'
];

function at(path: string) {
	fakePage.url = new SvelteURL(path, 'http://localhost');
	fakePage.route = { id: '/seeker/profile' };
}

const pdf = () => new File(['%PDF-1.4\n%%EOF\n'], 'cv-baru.pdf', { type: 'application/pdf' });

beforeEach(() => {
	nav.goto.mockClear();
	upload.mutateAsync.mockClear();
});

describe('TC-UX-408 profile page sections', () => {
	it('TC-UX-408 keeps every anchor, in page order, with the CV right after the basics', async () => {
		at('/seeker/profile');
		await page.viewport(1280, 900);
		await render(ProfilePageHost);
		await expect
			.element(page.getByRole('heading', { level: 1 }))
			.toHaveTextContent(m.profile_title());
		const found = ORDER.map((id) => document.getElementById(id));
		expect(found.every(Boolean)).toBe(true);
		for (let i = 1; i < found.length; i++) {
			const before = found[i - 1] as HTMLElement;
			const after = found[i] as HTMLElement;
			expect(before.compareDocumentPosition(after) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
		}
	});

	it('TC-UX-408 the section navigation links every section', async () => {
		at('/seeker/profile');
		await page.viewport(1280, 900);
		await render(ProfilePageHost);
		const sections = page.getByRole('navigation', { name: m.profile_sections_nav() });
		await expect.element(sections).toBeVisible();
		const hrefs = [...sections.element().querySelectorAll('a')].map((a) => a.getAttribute('href'));
		expect(hrefs).toEqual(ORDER.map((id) => `#${id}`));
	});
});

describe('TC-UX-408 a malformed fragment (URL state edge case)', () => {
	it('TC-UX-408 a hand-edited "#%" in the address still renders the profile', async () => {
		const errors: unknown[] = [];
		const keep = (e: ErrorEvent) => errors.push(e.error);
		window.addEventListener('error', keep);
		try {
			at('/seeker/profile#%');
			await render(ProfilePageHost);
			await expect
				.element(page.getByRole('navigation', { name: m.profile_sections_nav() }))
				.toBeVisible();
			await new Promise((r) => setTimeout(r, 50));
		} finally {
			window.removeEventListener('error', keep);
		}
		expect(errors).toEqual([]);
	});
});

describe('TC-UX-408 ?next after a CV upload (seeker-13)', () => {
	it('TC-UX-408 returns to the page in ?next once the CV is uploaded', async () => {
		at('/seeker/profile?next=%2Fjobs%2Ffrontend-intern');
		await render(ProfilePageHost);
		await userEvent.upload(page.getByLabelText(m.profile_resume_upload(), { exact: true }), pdf());
		await expect.poll(() => upload.mutateAsync.mock.calls.length).toBe(1);
		await expect.poll(() => nav.goto.mock.calls.length).toBe(1);
		expect(nav.goto.mock.calls[0][0]).toBe('/jobs/frontend-intern');
	});

	it('TC-UX-408 stays on the profile when ?next is not a same-origin path', async () => {
		at('/seeker/profile?next=%2F%2Fevil.example%2Fx');
		await render(ProfilePageHost);
		await userEvent.upload(page.getByLabelText(m.profile_resume_upload(), { exact: true }), pdf());
		await expect.poll(() => upload.mutateAsync.mock.calls.length).toBe(1);
		await new Promise((r) => setTimeout(r, 100));
		expect(nav.goto).not.toHaveBeenCalled();
	});

	it('TC-UX-408 stays on the profile without ?next', async () => {
		at('/seeker/profile');
		await render(ProfilePageHost);
		await userEvent.upload(page.getByLabelText(m.profile_resume_upload(), { exact: true }), pdf());
		await expect.poll(() => upload.mutateAsync.mock.calls.length).toBe(1);
		await new Promise((r) => setTimeout(r, 100));
		expect(nav.goto).not.toHaveBeenCalled();
	});
});
