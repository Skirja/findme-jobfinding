import { describe, expect, it } from 'vitest';
import { completenessItems } from './completeness.testing';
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
			profile_completeness_items: completenessItems([
				'full_name',
				'headline',
				'bio',
				'phone',
				'location',
				'resume'
			]),
			social_links: { github: 'github.com/budi' },
			preferences: {},
			verified_campuses: [
				{
					organization_id: 'c',
					name: 'Universitas Demo',
					campus_verified: true,
					verified_at: '2026-11-10T00:00:00Z'
				}
			],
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
		// TC-CAMPUS-804 (web): the Verified Student badge is part of what readers see.
		expect(v.verified_campuses).toEqual(p.verified_campuses);
	});

	it('TC-AI-638 shows the badges of verified profile skills, newest first', () => {
		const skill = (id: string, name: string, verified: boolean) => ({
			id: `us-${id}`,
			skill_id: id,
			name,
			category: 'technical' as const,
			level: 'advanced' as const,
			verified,
			verified_at: verified ? '2026-11-12T00:00:00Z' : null
		});
		const badge = (id: string, name: string, issued: string) => ({
			id: `b-${id}`,
			assessment_id: `a-${id}`,
			skill: { id, name, category: 'technical' },
			score: 80,
			issued_at: issued,
			skill_verified: true
		});
		const p = {
			user_id: 'u',
			full_name: 'A',
			headline: null,
			avatar_url: null,
			bio: null,
			location_city: null,
			verified_campuses: []
		} as unknown as Parameters<typeof toPublicProfile>[0];
		const v = toPublicProfile(
			p,
			[skill('go', 'Go', true), skill('js', 'JavaScript', true), skill('py', 'Python', false)],
			[],
			[],
			[],
			[
				badge('go', 'Go', '2026-11-10T00:00:00Z'),
				badge('js', 'JavaScript', '2026-11-12T00:00:00Z'),
				badge('py', 'Python', '2026-11-11T00:00:00Z'),
				badge('rm', 'Removed', '2026-11-13T00:00:00Z')
			]
		);
		expect(v.skill_badges).toEqual([
			{
				assessment_id: 'a-js',
				skill: { id: 'js', name: 'JavaScript', category: 'technical' },
				score: 80,
				issued_at: '2026-11-12T00:00:00Z'
			},
			{
				assessment_id: 'a-go',
				skill: { id: 'go', name: 'Go', category: 'technical' },
				score: 80,
				issued_at: '2026-11-10T00:00:00Z'
			}
		]);
	});
});
