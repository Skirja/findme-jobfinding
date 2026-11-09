import type { PublicOrganization } from './types';

/**
 * schema.org JSON-LD of a public organization profile (TDD §6.5): `Organization` for a
 * company, `CollegeOrUniversity` (a subtype) for a campus. Presigned URLs expire, so the logo
 * and photos are left out. `<` is escaped so the JSON can never close its script element.
 */
export function organizationJsonLd(o: PublicOrganization, url: string): string {
	const data: Record<string, unknown> = {
		'@context': 'https://schema.org',
		'@type': o.type === 'campus' ? 'CollegeOrUniversity' : 'Organization',
		name: o.name,
		url
	};
	if (o.description) data.description = o.description;
	if (o.website) data.sameAs = [o.website];
	if (o.location_city || o.location_province) {
		data.address = {
			'@type': 'PostalAddress',
			...(o.location_city ? { addressLocality: o.location_city } : {}),
			...(o.location_province ? { addressRegion: o.location_province } : {}),
			addressCountry: 'ID'
		};
	}
	if (o.employee_count) {
		data.numberOfEmployees = { '@type': 'QuantitativeValue', value: o.employee_count };
	}
	return JSON.stringify(data).replace(/</g, '\\u003c');
}
