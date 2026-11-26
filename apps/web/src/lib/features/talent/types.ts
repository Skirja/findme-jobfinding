import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type TalentCandidate = S['TalentCandidate'];
export type TalentSkill = S['TalentSkill'];
export type SentInvitation = S['SentInvitation'];
export type CandidateInvitation = S['CandidateInvitation'];
export type InvitationStatus = S['CandidateInvitationStatus'];
export type InvitationAnswer = S['CandidateInvitationResponse']['status'];
export type EmploymentType = S['JobEmploymentType'];
export type ExperienceLevel = S['JobExperienceLevel'];
export type PageMeta = S['PageMeta'];

/** A skill chosen as a filter: its id and the name to show. */
export interface FilterSkill {
	id: string;
	name: string;
}

/** The filters of the talent search (FR-361). Empty strings and nulls do not filter. */
export interface TalentFilter {
	q: string;
	skill: FilterSkill | null;
	badgeSkill: FilterSkill | null;
	minAtsScore: number | null;
	city: string;
	employmentType: EmploymentType | null;
	experienceLevel: ExperienceLevel | null;
	page: number;
}

/** A page of the talent pool. */
export interface TalentPage {
	items: TalentCandidate[];
	meta: PageMeta;
}

/** A page of the seeker's invitations. */
export interface InvitationPage {
	items: CandidateInvitation[];
	meta: PageMeta;
}

/**
 * The filter panel's edits before they are applied (employer-13): the filters without the
 * keyword and the page. A cleared number input binds as null or undefined.
 */
export interface TalentDraft {
	city: string;
	minAtsScore: number | null | undefined;
	employmentType: EmploymentType | null;
	experienceLevel: ExperienceLevel | null;
	skill: FilterSkill | null;
	badgeSkill: FilterSkill | null;
}
