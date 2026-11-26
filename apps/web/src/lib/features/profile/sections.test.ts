import { describe, expect, it } from 'vitest';
import type { ProfileCompletenessItem } from './dashboard/missions';
import {
	PROFILE_SECTIONS,
	activeSection,
	nextAfterUpload,
	resumeUploadHref,
	sectionProgress
} from './sections';

// TC-UX-408 (U4, design §B.7, seeker-07, seeker-13): the profile has one list of sections in
// page order. The anchors other pages link to keep their ids, the CV section comes right after
// the basics, the scrollspy picks the first section in view, and "Unggah CV" links carry the page
// to return to after the first upload.

describe('TC-UX-408 profile sections', () => {
	const ids = PROFILE_SECTIONS.map((s) => s.id);

	it('TC-UX-408 keeps the anchors other pages link to', () => {
		for (const id of ['skills', 'experiences', 'educations', 'badges', 'resumes', 'portfolios']) {
			expect(ids).toContain(id);
		}
	});

	it('TC-UX-408 moves the CV section up, right after the basics', () => {
		expect(ids.slice(0, 2)).toEqual(['basics', 'resumes']);
		expect(new Set(ids).size).toBe(ids.length);
	});

	it('TC-UX-408 every section has a label', () => {
		for (const s of PROFILE_SECTIONS) expect(s.label().trim()).not.toBe('');
	});
});

describe('TC-UX-408 activeSection (scrollspy)', () => {
	const order = ['basics', 'resumes', 'skills', 'video'];

	it('TC-UX-408 picks the first section in view, in page order', () => {
		expect(activeSection(order, new Set(['skills', 'resumes']), null)).toBe('resumes');
		expect(activeSection(order, new Set(['video']), 'basics')).toBe('video');
	});

	it('TC-UX-408 keeps the previous section while none is in view', () => {
		expect(activeSection(order, new Set(), 'skills')).toBe('skills');
		expect(activeSection(order, new Set(['unknown']), 'skills')).toBe('skills');
	});

	it('TC-UX-408 starts on the first section before any is seen', () => {
		expect(activeSection(order, new Set(), null)).toBe('basics');
	});
});

describe('TC-UX-408 ?next after the first CV upload (seeker-13)', () => {
	it('TC-UX-408 builds /seeker/profile?next=…#resumes', () => {
		expect(resumeUploadHref('/jobs/frontend-intern?tab=apply')).toBe(
			'/seeker/profile?next=%2Fjobs%2Ffrontend-intern%3Ftab%3Dapply#resumes'
		);
		expect(resumeUploadHref()).toBe('/seeker/profile#resumes');
	});

	it('TC-UX-408 drops a next that is not a same-origin path', () => {
		expect(resumeUploadHref('//evil.example/x')).toBe('/seeker/profile#resumes');
		expect(resumeUploadHref('https://evil.example')).toBe('/seeker/profile#resumes');
	});

	it('TC-UX-408 reads a safe next from the query only', () => {
		expect(nextAfterUpload(new URLSearchParams('next=%2Fjobs%2Fa'))).toBe('/jobs/a');
		expect(nextAfterUpload(new URLSearchParams('next=%2Fen%2Fjobs%2Fa'))).toBe('/en/jobs/a');
		expect(nextAfterUpload(new URLSearchParams('next=%2F%2Fevil.example'))).toBeNull();
		expect(nextAfterUpload(new URLSearchParams('next=%2Flogin'))).toBeNull();
		expect(nextAfterUpload(new URLSearchParams(''))).toBeNull();
	});
});

describe('TC-UX-408 sectionProgress (navigation hints from FR-203)', () => {
	const items = (done: string[]): ProfileCompletenessItem[] =>
		(
			[
				['full_name', 10],
				['headline', 10],
				['bio', 10],
				['phone', 5],
				['location', 5],
				['avatar', 10],
				['education', 15],
				['experience', 10],
				['skills', 15],
				['resume', 10]
			] as const
		).map(([key, weight]) => ({ key, weight, completed: done.includes(key) }));

	it('TC-UX-408 a section is done when all its items are, else shows the points it adds', () => {
		const progress = sectionProgress(items(['full_name', 'headline', 'resume', 'skills']), 45);
		expect(progress.get('resumes')).toEqual({ done: true, gain: 0 });
		expect(progress.get('skills')).toEqual({ done: true, gain: 0 });
		expect(progress.get('basics')).toEqual({ done: false, gain: 30 });
		expect(progress.get('educations')).toEqual({ done: false, gain: 15 });
		expect(progress.get('experiences')).toEqual({ done: false, gain: 10 });
		expect(progress.has('badges')).toBe(false);
	});

	it('TC-UX-408 shows no hints when the breakdown does not match the score', () => {
		expect(sectionProgress(items(['full_name']), 50).size).toBe(0);
		expect(sectionProgress([], 0).size).toBe(0);
	});
});
