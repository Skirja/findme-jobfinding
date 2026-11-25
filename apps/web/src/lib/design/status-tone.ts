// One status → tone map for every badge, chip and marker (findme-expressive.md §A.2 rules).
// Tones are colour roles, never the only signal: the badge text always names the status.
import type { components } from '#lib/api/schema.js';

type Schemas = components['schemas'];

export const STATUS_TONES = [
	'neutral',
	'primary',
	'tertiary',
	'info',
	'success',
	'warning',
	'destructive'
] as const;

export type StatusTone = (typeof STATUS_TONES)[number];

/** Tonal container (badges, chips, banners): `*-container` with its `on-*-container` text. */
export const toneContainerClass: Record<StatusTone, string> = {
	neutral: 'bg-surface-container-highest text-on-surface-variant',
	primary: 'bg-primary-container text-on-primary-container',
	tertiary: 'bg-tertiary-container text-on-tertiary-container',
	info: 'bg-info-container text-on-info-container',
	success: 'bg-success-container text-on-success-container',
	warning: 'bg-warning-container text-on-warning-container',
	destructive: 'bg-error-container text-on-error-container'
};

/** Solid fill (dots, counters, strong emphasis). */
export const toneSolidClass: Record<StatusTone, string> = {
	neutral: 'bg-inverse-surface text-inverse-on-surface',
	primary: 'bg-primary text-primary-foreground',
	tertiary: 'bg-tertiary text-on-tertiary',
	info: 'bg-info text-on-info',
	success: 'bg-success text-on-success',
	warning: 'bg-warning text-on-warning',
	destructive: 'bg-destructive text-destructive-foreground'
};

/** Text or icon colour on the page background or a card. */
export const toneTextClass: Record<StatusTone, string> = {
	neutral: 'text-on-surface-variant',
	primary: 'text-primary',
	tertiary: 'text-tertiary',
	info: 'text-info',
	success: 'text-success',
	warning: 'text-warning',
	destructive: 'text-destructive'
};

/** Status enums of the API (schema.d.ts) by domain, each mapped to its tone. */
export const statusTones = {
	application: {
		submitted: 'neutral',
		reviewed: 'info',
		shortlisted: 'primary',
		interview: 'primary',
		offered: 'success',
		rejected: 'neutral'
	} satisfies Record<Schemas['ApplicationStatus'], StatusTone>,
	job: {
		draft: 'neutral',
		active: 'success',
		closed: 'neutral',
		expired: 'warning'
	} satisfies Record<Schemas['JobStatus'], StatusTone>,
	moderation: {
		pending: 'warning',
		approved: 'success',
		flagged: 'destructive',
		rejected: 'destructive'
	} satisfies Record<Schemas['ModerationStatus'], StatusTone>,
	verification: {
		unverified: 'neutral',
		pending: 'warning',
		verified: 'success',
		rejected: 'destructive'
	} satisfies Record<Schemas['VerificationStatus'], StatusTone>,
	affiliation: {
		pending: 'warning',
		verified: 'success',
		rejected: 'destructive'
	} satisfies Record<Schemas['AffiliationStatus'], StatusTone>,
	review: {
		pending: 'warning',
		approved: 'success',
		rejected: 'destructive'
	} satisfies Record<Schemas['CompanyReviewStatus'], StatusTone>,
	invitation: {
		sent: 'info',
		accepted: 'success',
		declined: 'neutral',
		expired: 'neutral'
	} satisfies Record<Schemas['CandidateInvitationStatus'], StatusTone>,
	subscription: {
		trial: 'info',
		pending: 'warning',
		active: 'success',
		suspended: 'destructive',
		expired: 'neutral',
		cancelled: 'neutral'
	} satisfies Record<Schemas['SubscriptionStatus'], StatusTone>,
	invoice: {
		pending: 'warning',
		paid: 'success',
		failed: 'destructive',
		void: 'neutral'
	} satisfies Record<Schemas['InvoiceStatus'], StatusTone>,
	transaction: {
		pending: 'warning',
		success: 'success',
		failed: 'destructive'
	} satisfies Record<Schemas['AdminTransactionStatus'], StatusTone>,
	report: {
		pending: 'warning',
		reviewed: 'info',
		resolved: 'success',
		dismissed: 'neutral'
	} satisfies Record<Schemas['ReportStatus'], StatusTone>,
	user: {
		active: 'success',
		suspended: 'warning',
		banned: 'destructive',
		deleted: 'neutral'
	} satisfies Record<Schemas['AdminUserStatus'] | 'deleted', StatusTone>,
	content: {
		draft: 'neutral',
		published: 'success',
		archived: 'neutral'
	} satisfies Record<Schemas['ContentStatus'], StatusTone>,
	parse: {
		pending: 'info',
		parsed: 'success',
		parse_failed: 'destructive'
	} satisfies Record<Schemas['ParseStatus'], StatusTone>,
	conversation: {
		active: 'success',
		archived: 'neutral',
		blocked: 'destructive'
	} satisfies Record<Schemas['ConversationStatus'], StatusTone>
} as const;

export type StatusDomain = keyof typeof statusTones;

/** The tone of `status` in `domain`; an unknown (newer) status is neutral. */
export function statusTone(domain: StatusDomain, status: string): StatusTone {
	const map: Readonly<Record<string, StatusTone>> = statusTones[domain];
	return Object.hasOwn(map, status) ? map[status] : 'neutral';
}
