import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

// U7 (design doc §A illustrations, T-empty states): the page-level empty states of the public,
// seeker and communication pages show the illustration of their kind instead of the default
// inbox icon. Each entry lists the illustrations a file renders, in source order.

const features = dirname(fileURLToPath(import.meta.url));

const EXPECTED: Record<string, string[]> = {
	'chat/Inbox.svelte': ['EmptyInbox'],
	'notifications/NotificationCenter.svelte': ['EmptyNotifications'],
	'saved/SavedSearchesPage.svelte': ['EmptySearch'],
	'blog/BlogIndexPage.svelte': ['EmptySearch', 'EmptySearch'],
	'reviews/OrganizationReviewsPage.svelte': ['NotFound', 'EmptySearch'],
	'organization/PublicOrganizationView.svelte': ['EmptyJobs']
};

function illustrations(file: string): string[] {
	const code = readFileSync(join(features, file), 'utf8');
	return [...code.matchAll(/\{#snippet illustration\(\)\}\s*<(\w+)/g)].map((m) => m[1]);
}

describe('U7 empty states show their illustration', () => {
	for (const [file, expected] of Object.entries(EXPECTED)) {
		it(`U7 ${file} empty states use ${expected.join(', ')}`, () => {
			expect(illustrations(file)).toEqual(expected);
		});
	}
});
