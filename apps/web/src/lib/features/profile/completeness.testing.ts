import type { ProfileCompletenessItem } from './dashboard/missions';

/** The FR-203 components with their weights, in SRS order (they add up to 100). */
const FR_203: [ProfileCompletenessItem['key'], number][] = [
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
];

/**
 * Test-only `profile_completeness_items` as the contract requires them (all ten FR-203
 * components): the given ones are completed, so their weights are the profile's completeness.
 */
export function completenessItems(
	completed: ProfileCompletenessItem['key'][]
): ProfileCompletenessItem[] {
	return FR_203.map(([key, weight]) => ({ key, weight, completed: completed.includes(key) }));
}
