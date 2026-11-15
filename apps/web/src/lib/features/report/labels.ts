import { m } from '#lib/paraglide/messages.js';
import type { ReportReason, ReportTargetType } from './types';

/** `ReportReason` in the contract's order. */
export const REASONS: ReportReason[] = ['spam', 'inappropriate', 'fraud', 'other'];

const REASON: Record<ReportReason, () => string> = {
	spam: m.report_reason_spam,
	inappropriate: m.report_reason_inappropriate,
	fraud: m.report_reason_fraud,
	other: m.report_reason_other
};

export function reasonLabel(r: ReportReason): string {
	return REASON[r]();
}

const TARGET: Record<ReportTargetType, () => string> = {
	user: m.report_target_user,
	organization: m.report_target_organization,
	job: m.report_target_job,
	message: m.report_target_message,
	company_review: m.report_target_company_review
};

export function targetLabel(t: ReportTargetType): string {
	return TARGET[t]();
}
