import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

// design-system-13 (U7, design doc §A skeletons): a page's loading skeleton takes the shape of
// the content it stands for (list, card, detail, table), so the layout does not jump when the
// data arrives. Each page-level <Loading> of the seeker, public and communication pages below
// names its variant; the default "lines" is for small blocks inside a card.

const features = dirname(fileURLToPath(import.meta.url));

const EXPECTED: Record<string, string[]> = {
	'ai/CareerGuidePage.svelte': ['detail', 'detail', 'list'],
	'ai/ResumeAnalyzerPage.svelte': ['lines', 'detail', 'detail', 'list'],
	'blog/BlogIndexPage.svelte': ['card'],
	'chat/Inbox.svelte': ['list'],
	'notifications/NotificationCenter.svelte': ['list'],
	'notifications/PreferencesPage.svelte': ['lines'],
	'profile/ProfilePage.svelte': ['detail'],
	'recommendations/RecommendationsWidget.svelte': ['list'],
	'reviews/OrganizationReviewsPage.svelte': ['detail', 'list'],
	'saved/SavedSearchesPage.svelte': ['list'],
	'auth/SessionList.svelte': ['list'],
	// U7 review: the remaining page-level loaders of the employer, campus, billing and assessment
	// pages and of the public detail routes. The job detail keeps "lines" under the preview
	// header it has already drawn (the description text), then "detail" for the whole page.
	'talent/TalentSearchPage.svelte': ['card', 'card'],
	'talent/CandidateProfilePage.svelte': ['detail'],
	'billing/InvoiceView.svelte': ['detail'],
	'assessments/AssessmentRunner.svelte': ['list'],
	'organization/OrganizationPage.svelte': ['detail'],
	'campus/CampusDashboardPage.svelte': ['card', 'lines', 'lines'],
	'jobs-manage/JobEditPage.svelte': ['detail'],
	'cms/ContentEditorPage.svelte': ['detail'],
	'../../routes/(public)/jobs/[slug]/+page.svelte': ['lines', 'detail'],
	'../../routes/(public)/blog/[slug]/+page.svelte': ['detail'],
	'../../routes/seeker/profile/preview/+page.svelte': ['detail']
};

function variants(file: string): string[] {
	const code = readFileSync(join(features, file), 'utf8');
	return [...code.matchAll(/<Loading\b([^>]*)\/>/g)].map(
		(m) => m[1].match(/variant="(\w+)"/)?.[1] ?? '(none)'
	);
}

describe('design-system-13 skeletons take the shape of the content', () => {
	for (const [file, expected] of Object.entries(EXPECTED)) {
		it(`design-system-13 ${file} names its skeleton variants`, () => {
			expect(variants(file)).toEqual(expected);
		});
	}
});
