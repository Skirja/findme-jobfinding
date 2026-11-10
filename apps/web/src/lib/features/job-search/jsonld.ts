import type { JobDetail } from './types';

const EMPLOYMENT: Record<JobDetail['employment_type'], string> = {
	internship: 'INTERN',
	full_time: 'FULL_TIME',
	part_time: 'PART_TIME',
	contract: 'CONTRACTOR',
	freelance: 'CONTRACTOR'
};

/**
 * schema.org `JobPosting` JSON-LD of a public job (FR-319, FR-320, TDD §6.5), rendered
 * client-side. `validThrough` is the end of the application deadline day in Asia/Jakarta;
 * a closed or expired job ends at its closing time (or today) so crawlers drop it. The logo
 * URL is presigned and expires, so it is left out. `<` is escaped so the JSON can never
 * close its script element.
 */
export function jobPostingJsonLd(
	j: JobDetail,
	url: string,
	orgUrl: string,
	now = new Date()
): string {
	const data: Record<string, unknown> = {
		'@context': 'https://schema.org',
		'@type': 'JobPosting',
		title: j.title,
		description: [j.description, j.requirements].filter(Boolean).join('\n\n'),
		datePosted: j.posted_at,
		employmentType: EMPLOYMENT[j.employment_type],
		url,
		identifier: { '@type': 'PropertyValue', name: j.organization.name, value: j.id },
		hiringOrganization: { '@type': 'Organization', name: j.organization.name, sameAs: orgUrl }
	};
	const validThrough = validUntil(j, now);
	if (validThrough) data.validThrough = validThrough;
	if (j.location_city || j.location_province) {
		data.jobLocation = {
			'@type': 'Place',
			address: {
				'@type': 'PostalAddress',
				...(j.location_city ? { addressLocality: j.location_city } : {}),
				...(j.location_province ? { addressRegion: j.location_province } : {}),
				addressCountry: 'ID'
			}
		};
	}
	if (j.is_remote) {
		data.jobLocationType = 'TELECOMMUTE';
		data.applicantLocationRequirements = { '@type': 'Country', name: 'Indonesia' };
	}
	if (j.salary_min !== null || j.salary_max !== null) {
		data.baseSalary = {
			'@type': 'MonetaryAmount',
			currency: j.currency,
			value: {
				'@type': 'QuantitativeValue',
				...(j.salary_min !== null ? { minValue: j.salary_min } : {}),
				...(j.salary_max !== null ? { maxValue: j.salary_max } : {}),
				unitText: 'MONTH'
			}
		};
	}
	if (j.experience_years_min > 0) {
		data.experienceRequirements = {
			'@type': 'OccupationalExperienceRequirements',
			monthsOfExperience: j.experience_years_min * 12
		};
	}
	return JSON.stringify(data).replace(/</g, '\\u003c');
}

/** `validThrough`: the deadline's last moment in WIB, or the end of a closed posting. */
export function validUntil(j: JobDetail, now: Date): string | null {
	if (j.status !== 'active') return j.closed_at ?? now.toISOString();
	if (!j.application_deadline) return null;
	return `${j.application_deadline}T23:59:59+07:00`;
}
