import type { Education, Experience, Portfolio, Profile, PublicProfile, UserSkill } from './types';

/**
 * The seeker's own profile in the shape authorized readers get from `GET /users/{id}` (FR-212).
 * Seekers cannot call that endpoint, so the preview is built from their own data, keeping
 * only the fields the public read returns: no contact data, no files.
 */
export function toPublicProfile(
	p: Profile,
	skills: UserSkill[],
	educations: Education[],
	experiences: Experience[],
	portfolios: Portfolio[]
): PublicProfile {
	return {
		user_id: p.user_id,
		full_name: p.full_name,
		headline: p.headline,
		avatar_url: p.avatar_url,
		bio: p.bio,
		location_city: p.location_city,
		skills: skills.map((s) => ({ name: s.name, level: s.level, verified: s.verified })),
		educations,
		experiences,
		portfolios,
		skill_badges: [],
		verified_campuses: p.verified_campuses
	};
}
