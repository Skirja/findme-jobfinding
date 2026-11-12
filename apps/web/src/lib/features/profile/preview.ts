import type { Badge } from '#lib/features/assessments/types.js';
import type { Education, Experience, Portfolio, Profile, PublicProfile, UserSkill } from './types';

/**
 * The seeker's own profile in the shape authorized readers get from `GET /users/{id}` (FR-212).
 * Seekers cannot call that endpoint, so the preview is built from their own data, keeping
 * only the fields the public read returns: no contact data, no files. Skill badges (FR-638)
 * are the seeker's AI badges whose skill is still on the profile and verified, newest first,
 * as User derives them for the public read (ADR-0026 §8).
 */
export function toPublicProfile(
	p: Profile,
	skills: UserSkill[],
	educations: Education[],
	experiences: Experience[],
	portfolios: Portfolio[],
	badges: Badge[] = []
): PublicProfile {
	const verified = new Set(skills.filter((s) => s.verified).map((s) => s.skill_id));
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
		skill_badges: badges
			.filter((b) => verified.has(b.skill.id))
			.sort((a, b) => b.issued_at.localeCompare(a.issued_at))
			.map((b) => ({
				assessment_id: b.assessment_id,
				skill: b.skill,
				score: b.score,
				issued_at: b.issued_at
			})),
		verified_campuses: p.verified_campuses
	};
}
