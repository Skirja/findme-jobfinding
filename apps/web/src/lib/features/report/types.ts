import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type Report = S['Report'];
export type ReportReason = S['ReportReason'];
export type ReportTargetType = S['ReportTargetType'];
export type CreateReportRequest = S['CreateReportRequest'];

/**
 * What is reported. A job carries its organization, so its members are not offered it. A
 * company review is anonymous (ADR-0032 §4), so every signed-in user is offered it.
 */
export type ReportTarget =
	| { type: 'user'; id: string }
	| { type: 'organization'; id: string }
	| { type: 'job'; id: string; organizationId: string }
	| { type: 'company_review'; id: string };

/** Who is looking: signed in or not, and the organization the caller belongs to, if any. */
export interface ReportViewer {
	signedIn: boolean;
	userId: string | null;
	organizationId: string | null;
}
