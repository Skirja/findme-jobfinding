import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type AffiliationStatus = S['AffiliationStatus'];
export type StudentAffiliation = S['StudentAffiliation'];
export type CampusStudent = S['CampusStudent'];
export type CampusDashboard = S['CampusDashboard'];
export type CampusStats = S['CampusStats'];
export type CampusSummary = S['CampusSummary'];
export type VerifiedCampus = S['VerifiedCampus'];
export type PageMeta = S['PageMeta'];
export type Download = S['Download'];

export interface CampusStudentPage {
	items: CampusStudent[];
	meta: PageMeta;
}

export interface CampusPage {
	items: CampusSummary[];
	meta: PageMeta;
}
