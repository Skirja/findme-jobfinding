import { describe, expect, it } from 'vitest';
import { toPublicProfile } from './preview';
import type { Profile } from './types';

// TC-USER-212 (web): the preview shows what authorized readers see: no contact data.
describe('toPublicProfile', () => {
	it('drops phone, social links, preferences and language', () => {
		const p: Profile = {
			id: 'p',
			user_id: 'u',
			full_name: 'Budi',
			phone: '+628123456789',
			bio: 'bio',
			location_city: 'Bandung',
			location_province: 'Jawa Barat',
			avatar_url: null,
			headline: 'CS',
			language: 'id',
			profile_completeness: 50,
			social_links: { github: 'github.com/budi' },
			preferences: {},
			created_at: '2026-11-09T00:00:00Z',
			updated_at: '2026-11-09T00:00:00Z'
		};
		const v = toPublicProfile(
			p,
			[
				{
					id: 's',
					skill_id: 'k',
					name: 'Go',
					category: 'technical',
					level: 'advanced',
					verified: false,
					verified_at: null
				}
			],
			[],
			[],
			[]
		);
		expect(v).not.toHaveProperty('phone');
		expect(v).not.toHaveProperty('social_links');
		expect(v.skills).toEqual([{ name: 'Go', level: 'advanced', verified: false }]);
		expect(v.skill_badges).toEqual([]);
	});
});
