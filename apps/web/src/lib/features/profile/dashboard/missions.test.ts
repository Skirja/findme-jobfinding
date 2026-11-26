import { describe, expect, it } from 'vitest';
import { MISSION_ANCHORS, profileMissions, type ProfileCompletenessItem } from './missions';

// TC-UX-401 (U4, UI-27, FR-203, ADR-0038): the "Misi berikutnya" cards come from the server's
// `profile_completeness_items`, never from a client copy of the FR-203 rule. The completed
// weights add up to `profile_completeness`; every open item is a mission linking to the profile
// section that completes it, the heaviest first. When the breakdown does not add up, the
// dashboard shows the server's number without a breakdown instead of inventing one.

/** FR-203 weights, in the order of the SRS text; 45 % completed. */
const fixture: ProfileCompletenessItem[] = [
	{ key: 'full_name', weight: 10, completed: true },
	{ key: 'headline', weight: 10, completed: true },
	{ key: 'bio', weight: 10, completed: false },
	{ key: 'phone', weight: 5, completed: true },
	{ key: 'location', weight: 5, completed: true },
	{ key: 'avatar', weight: 10, completed: false },
	{ key: 'education', weight: 15, completed: true },
	{ key: 'experience', weight: 10, completed: false },
	{ key: 'skills', weight: 15, completed: false },
	{ key: 'resume', weight: 10, completed: false }
];

const sum = (items: { weight: number }[]) => items.reduce((n, i) => n + i.weight, 0);

describe('TC-UX-401 profile missions', () => {
	it('TC-UX-401 completed weights equal profile_completeness and missions hold the rest', () => {
		const result = profileMissions(fixture, 45);
		expect(result.consistent).toBe(true);
		expect(sum(fixture.filter((i) => i.completed))).toBe(45);
		expect(sum(result.missions)).toBe(100 - 45);
		expect(result.missions.every((mission) => mission.weight > 0)).toBe(true);
	});

	it('TC-UX-401 lists only open items, heaviest first, ties in server order', () => {
		const { missions } = profileMissions(fixture, 45);
		expect(missions.map((mission) => mission.key)).toEqual([
			'skills',
			'bio',
			'avatar',
			'experience',
			'resume'
		]);
	});

	it('TC-UX-401 every mission links to the profile section that completes it', () => {
		const { missions } = profileMissions(fixture, 45);
		expect(Object.fromEntries(missions.map((mission) => [mission.key, mission.href]))).toEqual({
			skills: '/seeker/profile#skills',
			bio: '/seeker/profile#basics',
			avatar: '/seeker/profile#basics',
			experience: '/seeker/profile#experiences',
			resume: '/seeker/profile#resumes'
		});
	});

	it('TC-UX-401 maps every FR-203 component to an existing profile anchor', () => {
		expect(MISSION_ANCHORS).toEqual({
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
		});
	});

	it('TC-UX-401 a complete profile has no missions', () => {
		const done = fixture.map((i) => ({ ...i, completed: true }));
		expect(profileMissions(done, 100)).toEqual({ consistent: true, missions: [] });
	});

	it('TC-UX-401 a breakdown that does not add up is not shown', () => {
		expect(profileMissions(fixture, 50)).toEqual({ consistent: false, missions: [] });
		const short = fixture.slice(1);
		expect(profileMissions(short, 35)).toEqual({ consistent: false, missions: [] });
		expect(profileMissions([], 0)).toEqual({ consistent: false, missions: [] });
		const twice = [...fixture.slice(0, -1), { key: 'bio' as const, weight: 10, completed: false }];
		expect(profileMissions(twice, 45)).toEqual({ consistent: false, missions: [] });
	});
});
