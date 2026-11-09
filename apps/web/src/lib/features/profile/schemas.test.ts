import { describe, expect, it } from 'vitest';
import {
	basicsSchema,
	educationSchema,
	experienceSchema,
	isWebUrl,
	orNull,
	portfolioSchema,
	preferencesSchema,
	splitLines
} from './schemas';

const basics = {
	full_name: 'Budi',
	headline: '',
	bio: '',
	phone: '',
	location_city: '',
	location_province: '',
	github: '',
	linkedin: '',
	twitter: '',
	website: ''
};

// TC-USER-201, TC-USER-213 (web): profile basics mirror the contract.
describe('basicsSchema', () => {
	it('accepts empty optional fields and a +62 phone', () => {
		expect(basicsSchema.safeParse(basics).success).toBe(true);
		expect(basicsSchema.safeParse({ ...basics, phone: '+628123456789' }).success).toBe(true);
	});
	it.each(['08123456789', '+62 812', '+6281'])('rejects phone %s', (phone) => {
		expect(basicsSchema.safeParse({ ...basics, phone }).success).toBe(false);
	});
	it('needs a name', () => {
		expect(basicsSchema.safeParse({ ...basics, full_name: '  ' }).success).toBe(false);
	});
});

// TC-USER-214 (web): salary range and list limits.
describe('preferencesSchema', () => {
	const prefs = {
		employment_type: ['internship'] as const,
		experience_level: ['entry_level'] as const,
		salary_min: '5000000',
		salary_max: '10000000',
		remote: 'yes' as const,
		industries: 'technology, finance'
	};
	it('accepts a valid range', () => {
		expect(preferencesSchema.safeParse(prefs).success).toBe(true);
	});
	it('rejects max below min on salary_max', () => {
		const r = preferencesSchema.safeParse({ ...prefs, salary_max: '1' });
		expect(r.success).toBe(false);
		expect(r.error?.issues[0].path).toEqual(['salary_max']);
	});
	it('rejects more than 10 industries', () => {
		const industries = Array.from({ length: 11 }, (_, i) => `i${i}`).join(',');
		expect(preferencesSchema.safeParse({ ...prefs, industries }).success).toBe(false);
	});
});

// TC-USER-204, TC-USER-205 (web): current entries have no end date; finished ones end after start.
describe('educationSchema and experienceSchema', () => {
	const edu = {
		institution: 'UI',
		degree: 'S1' as const,
		field_of_study: '',
		gpa: '3.75',
		start_date: '2023-08-01',
		end_date: '',
		is_current: true,
		description: ''
	};
	it('accepts a current education', () => {
		expect(educationSchema.safeParse(edu).success).toBe(true);
	});
	it.each([
		[{ is_current: false }, 'end_date'],
		[{ is_current: false, end_date: '2023-01-01' }, 'end_date'],
		[{ end_date: '2024-01-01' }, 'end_date'],
		[{ gpa: '4.5' }, 'gpa']
	])('rejects %o on %s', (patch, field) => {
		const r = educationSchema.safeParse({ ...edu, ...patch });
		expect(r.success).toBe(false);
		expect(r.error?.issues[0].path).toEqual([field]);
	});
	it('limits achievements to 10 lines', () => {
		const exp = {
			company_name: 'Tokopedia',
			position: 'Intern',
			employment_type: 'internship' as const,
			start_date: '2025-06-01',
			end_date: '2025-08-31',
			is_current: false,
			description: '',
			achievements: 'a\nb'
		};
		expect(experienceSchema.safeParse(exp).success).toBe(true);
		expect(
			experienceSchema.safeParse({ ...exp, achievements: Array(11).fill('x').join('\n') }).success
		).toBe(false);
	});
});

// TC-USER-210 (web): portfolio links are absolute http(s) URLs.
describe('portfolio', () => {
	it.each(['https://budi.dev', 'http://x.y/z'])('accepts %s', (url) => {
		expect(isWebUrl(url)).toBe(true);
	});
	it.each(['javascript:alert(1)', 'budi.dev', 'ftp://x.y', ''])('rejects %s', (url) => {
		expect(isWebUrl(url)).toBe(false);
		expect(
			portfolioSchema.safeParse({ title: 't', url, type: 'website', description: '' }).success
		).toBe(false);
	});
});

describe('helpers', () => {
	it('maps empty strings to null and splits lines', () => {
		expect(orNull('  ')).toBeNull();
		expect(orNull(' a ')).toBe('a');
		expect(splitLines(' a \n\n b ')).toEqual(['a', 'b']);
	});
});
