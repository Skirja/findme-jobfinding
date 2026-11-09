import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type Organization = S['Organization'];
export type OrganizationType = S['OrganizationType'];
export type OrganizationCreate = S['OrganizationCreate'];
export type OrganizationUpdate = S['OrganizationUpdate'];
export type CultureUpdate = S['CultureUpdate'];
export type AcademicMetadata = S['AcademicMetadata'];
export type PublicOrganization = S['PublicOrganization'];
export type Member = S['Member'];
export type MemberRole = S['MemberRole'];
export type Invitation = S['Invitation'];
export type InviteRole = S['InviteRole'];
export type VerificationStatus = S['VerificationStatus'];
