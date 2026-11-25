import type { components } from '#lib/api/schema.js';

/** One weighted FR-203 component of the profile completeness, as the user service reports it. */
export type ProfileCompletenessItem = components['schemas']['ProfileCompletenessItem'];
export type CompletenessKey = ProfileCompletenessItem['key'];

/**
 * The profile section (element id on `/seeker/profile`) where each FR-203 component is
 * completed. The basic fields and the avatar sit in the basics card.
 */
export const MISSION_ANCHORS: Record<CompletenessKey, string> = {
	full_name: 'basics',
	headline: 'basics',
	bio: 'basics',
	phone: 'basics',
	location: 'basics',
	avatar: 'basics',
	education: 'educations',
	experience: 'experiences',
	skills: 'skills',
	resume: 'resumes'
};

/** An open FR-203 component: what to do, what it adds and where it is done (unlocalized). */
export interface Mission {
	key: CompletenessKey;
	weight: number;
	href: string;
}

/**
 * The "Misi berikutnya" list (UI-27, design doc §B.6): every component that is not completed,
 * heaviest first, ties in the server's order, each linking to its profile section.
 *
 * The server's breakdown is used only when it is consistent: one item per FR-203 component,
 * weights adding up to 100, and the completed weights adding up to `profile_completeness`.
 * Otherwise `consistent` is false and no mission is listed, so the dashboard shows the server's
 * percentage without a breakdown rather than a list that contradicts it.
 */
export function profileMissions(
	items: readonly ProfileCompletenessItem[],
	completeness: number
): { consistent: boolean; missions: Mission[] } {
	const keys = new Set(items.map((i) => i.key));
	const known = Object.keys(MISSION_ANCHORS);
	const total = items.reduce((n, i) => n + i.weight, 0);
	const done = items.reduce((n, i) => n + (i.completed ? i.weight : 0), 0);
	const consistent =
		items.length === known.length &&
		keys.size === items.length &&
		known.every((k) => keys.has(k as CompletenessKey)) &&
		total === 100 &&
		done === completeness;
	if (!consistent) return { consistent: false, missions: [] };

	const missions = items
		.map((item, index) => ({ item, index }))
		.filter(({ item }) => !item.completed)
		.sort((a, b) => b.item.weight - a.item.weight || a.index - b.index)
		.map(({ item }) => ({
			key: item.key,
			weight: item.weight,
			href: `/seeker/profile#${MISSION_ANCHORS[item.key]}`
		}));
	return { consistent: true, missions };
}
