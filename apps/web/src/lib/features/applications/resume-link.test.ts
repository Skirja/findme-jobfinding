import { describe, expect, it } from 'vitest';
import { uploadResumeHref } from './resume-link';

// TC-JOB-331 (U4, seeker-13, design doc §Z P1): "Unggah CV" from a job opens the resumes section
// of the profile and carries the job page as `next` (before the hash), so the profile can send
// the seeker back after the first upload. An unsafe `next` is dropped.
describe('uploadResumeHref', () => {
	it('TC-JOB-331 opens the profile resumes with the job page as next', () => {
		expect(uploadResumeHref('/jobs/analis-data-magang-0192')).toBe(
			'/seeker/profile?next=%2Fjobs%2Fanalis-data-magang-0192#resumes'
		);
	});

	it('TC-JOB-331 keeps the locale prefix of the page in next', () => {
		const href = uploadResumeHref('/en/jobs/analis-data-magang-0192');
		expect(new URL(href, 'http://x.test').searchParams.get('next')).toBe(
			'/en/jobs/analis-data-magang-0192'
		);
		expect(href.endsWith('#resumes')).toBe(true);
	});

	it('TC-JOB-331 drops a next that leaves the site', () => {
		expect(uploadResumeHref('//evil.example/x')).toBe('/seeker/profile#resumes');
		expect(uploadResumeHref('https://evil.example')).toBe('/seeker/profile#resumes');
	});
});
