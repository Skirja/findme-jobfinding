import { describe, expect, it } from 'vitest';
import { organizationJsonLd } from './jsonld';
import { canManage, inviteRolesFor } from './labels';
import {
	academicBody,
	academicSchema,
	cultureBody,
	cultureSchema,
	inviteSchema,
	organizationBody,
	organizationSchema
} from './schemas';
import type { PublicOrganization } from './types';
import { checkImage } from './upload';

const org = {
	name: 'Tech Startup',
	description: '',
	industry: 'IT',
	website: '',
	location_city: '',
	location_province: '',
	employee_count: 25 as number | null
};

// TC-ORG-221 (web): the organization form mirrors the contract.
describe('organizationSchema', () => {
	it('accepts a minimal organization', () => {
		expect(
			organizationSchema.safeParse({ ...org, industry: '', employee_count: null }).success
		).toBe(true);
	});
	it.each([
		['name', ' a '],
		['website', 'tech.id'],
		['website', 'ftp://tech.id'],
		['employee_count', 0],
		['employee_count', 1.5],
		['employee_count', '25']
	])('rejects %s=%s', (field, value) => {
		expect(organizationSchema.safeParse({ ...org, [field]: value }).success).toBe(false);
	});
	// Regression (S3 browser demo): a number input binds a number, or null when cleared.
	it('accepts the values a number input binds', () => {
		expect(organizationSchema.safeParse({ ...org, employee_count: 45 }).success).toBe(true);
		expect(organizationSchema.safeParse({ ...org, employee_count: null }).success).toBe(true);
	});
	it('sends company-only fields for a company only (FR-221)', () => {
		expect(organizationBody('company', org)).toMatchObject({ industry: 'IT', employee_count: 25 });
		const campus = organizationBody('campus', org);
		expect(campus).not.toHaveProperty('industry');
		expect(campus).not.toHaveProperty('employee_count');
		expect(campus.description).toBeNull();
	});
});

// TC-ORG-224 (web): culture, benefits and academic metadata.
describe('extension schemas', () => {
	it('splits lines and rejects duplicates', () => {
		const d = { values: 'Open\n\n Kind ', description: '', benefits: 'BPJS' };
		expect(cultureSchema.safeParse(d).success).toBe(true);
		expect(cultureBody(d)).toEqual({
			culture: { values: ['Open', 'Kind'], description: null },
			benefits: ['BPJS']
		});
		expect(cultureSchema.safeParse({ ...d, values: 'Open\nopen' }).success).toBe(false);
		expect(
			cultureSchema.safeParse({
				...d,
				benefits: Array.from({ length: 31 }, (_, i) => `b${i}`).join('\n')
			}).success
		).toBe(false);
	});
	it('maps academic metadata', () => {
		const d = {
			accreditation: 'Unggul',
			faculties: 'Teknik',
			study_programs: '',
			student_count: null as number | null
		};
		expect(academicSchema.safeParse(d).success).toBe(true);
		expect(academicBody(d)).toEqual({
			accreditation: 'Unggul',
			faculties: ['Teknik'],
			study_programs: [],
			student_count: null
		});
		expect(academicSchema.safeParse({ ...d, student_count: -1 }).success).toBe(false);
		expect(academicSchema.safeParse({ ...d, student_count: 12000 }).success).toBe(true);
	});
});

// TC-ORG-226 (web): invitation form and roles per type.
describe('members', () => {
	it('validates the invitation', () => {
		expect(inviteSchema.safeParse({ email: 'hr@tech.id', role: 'hr' }).success).toBe(true);
		expect(inviteSchema.safeParse({ email: 'nope', role: 'hr' }).success).toBe(false);
		expect(inviteSchema.safeParse({ email: 'hr@tech.id', role: 'owner' }).success).toBe(false);
	});
	it('offers the roles of the type', () => {
		expect(inviteRolesFor('company')).toEqual(['hr', 'recruiter']);
		expect(inviteRolesFor('campus')).toEqual(['campus_admin', 'staff']);
	});
	it('knows the managers', () => {
		expect(canManage('company', 'hr')).toBe(true);
		expect(canManage('company', 'recruiter')).toBe(false);
		expect(canManage('campus', 'campus_admin')).toBe(true);
		expect(canManage('campus', 'staff')).toBe(false);
		expect(canManage('campus', 'owner')).toBe(true);
	});
});

// TC-ORG-222, TC-ORG-223 (web): image checks before upload.
describe('checkImage', () => {
	it('enforces type and size per kind', () => {
		expect(checkImage('logo', { type: 'image/png', size: 2 * 1024 * 1024 })).toBeNull();
		expect(checkImage('logo', { type: 'image/png', size: 2 * 1024 * 1024 + 1 })).toBe('size');
		expect(checkImage('photo', { type: 'image/webp', size: 5 * 1024 * 1024 })).toBeNull();
		expect(checkImage('photo', { type: 'image/gif', size: 10 })).toBe('type');
		expect(checkImage('logo', { type: '', size: 10, name: 'a.JPG' })).toBeNull();
		expect(checkImage('logo', { type: 'image/png', size: 0 })).toBe('empty');
	});
});

// TC-ORG-225 (web): JSON-LD of the public profile.
describe('organizationJsonLd', () => {
	const p: PublicOrganization = {
		id: '0192a3b4-0000-7000-8000-000000000001',
		type: 'company',
		name: 'Tech </script> Co',
		slug: 'tech-co',
		logo_url: 'https://s3/logo?sig',
		description: 'We build',
		industry: 'IT',
		website: 'https://tech.id',
		location_city: 'Jakarta',
		location_province: null,
		employee_count: 20,
		photos: [],
		culture: null,
		benefits: [],
		academic_metadata: null,
		verified: true,
		active_jobs: []
	};
	it('describes the organization without presigned URLs', () => {
		const raw = organizationJsonLd(p, 'https://findme.id/organizations/tech-co');
		expect(raw).not.toContain('</script>');
		const json = JSON.parse(raw);
		expect(json).toMatchObject({
			'@type': 'Organization',
			name: 'Tech </script> Co',
			sameAs: ['https://tech.id'],
			address: { addressLocality: 'Jakarta', addressCountry: 'ID' },
			numberOfEmployees: { value: 20 }
		});
		expect(raw).not.toContain('s3/logo');
		expect(JSON.parse(organizationJsonLd({ ...p, type: 'campus' }, 'u'))['@type']).toBe(
			'CollegeOrUniversity'
		);
	});
});
