import { isApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';
import type { ApplicationStatus, TargetStatus } from './types';

/** Every status, in pipeline order, `rejected` last (filter tabs). */
export const STATUSES: ApplicationStatus[] = [
	'submitted',
	'reviewed',
	'shortlisted',
	'interview',
	'offered',
	'rejected'
];

/** The forward pipeline (FR-337, ADR-0020): a change moves right and may skip stages. */
export const PIPELINE = ['submitted', 'reviewed', 'shortlisted', 'interview', 'offered'] as const;

/** `offered` and `rejected` are final. */
export function isFinal(s: ApplicationStatus): boolean {
	return s === 'offered' || s === 'rejected';
}

/**
 * The statuses an application in `s` may move to: any later pipeline stage, and `rejected`
 * from any open status. Final statuses move nowhere (anything else is `409 INVALID_STATE`).
 */
export function nextStatuses(s: ApplicationStatus): TargetStatus[] {
	if (isFinal(s)) return [];
	const at = PIPELINE.indexOf(s as (typeof PIPELINE)[number]);
	const forward = PIPELINE.slice(at + 1) as TargetStatus[];
	return [...forward, 'rejected'];
}

/** The targets valid for every one of the given statuses (the bulk action's choices). */
export function commonTargets(statuses: readonly ApplicationStatus[]): TargetStatus[] {
	if (statuses.length === 0) return [];
	return nextStatuses('submitted').filter((t) =>
		statuses.every((s) => nextStatuses(s).includes(t))
	);
}

const INDEXED = /^application_ids\[(\d+)\]$/;

/**
 * The ids a failed bulk change refused: a `409 INVALID_STATE` names them as
 * `application_ids[<index>]` of the request (FR-339). Any other failure names none.
 */
export function bulkFailedIds(err: unknown, ids: readonly string[]): string[] {
	if (!isApiError(err) || err.code !== 'INVALID_STATE') return [];
	const out: string[] = [];
	for (const e of err.errors) {
		const match = INDEXED.exec(e.field);
		if (!match) continue;
		const id = ids[Number(match[1])];
		if (id !== undefined && !out.includes(id)) out.push(id);
	}
	return out;
}

/** One stage of the seeker's timeline (FR-335). */
export interface TimelineStep {
	status: ApplicationStatus;
	state: 'done' | 'current' | 'upcoming';
	/** Known only for `submitted` (applied_at) and the current stage (status_updated_at). */
	date: string | null;
}

/**
 * The pipeline as the seeker sees it. There is no status history: only the apply time and the
 * time of the current status are known, and an employer may skip stages (ADR-0020). So the
 * timeline shows submitted, the current status and the stages still ahead; the stages in
 * between are left out rather than claimed as done. A rejected application shows submitted,
 * then rejected.
 */
export function timeline(
	status: ApplicationStatus,
	appliedAt: string,
	statusUpdatedAt: string
): TimelineStep[] {
	if (status === 'rejected') {
		return [
			{ status: 'submitted', state: 'done', date: appliedAt },
			{ status: 'rejected', state: 'current', date: statusUpdatedAt }
		];
	}
	const at = PIPELINE.indexOf(status);
	const steps: TimelineStep[] = [];
	PIPELINE.forEach((s, i) => {
		if (i === at) {
			steps.push({ status: s, state: 'current', date: i === 0 ? appliedAt : statusUpdatedAt });
		} else if (i === 0) {
			steps.push({ status: s, state: 'done', date: appliedAt });
		} else if (i > at) {
			steps.push({ status: s, state: 'upcoming', date: null });
		}
	});
	return steps;
}

const LABELS: Record<ApplicationStatus, () => string> = {
	submitted: m.apps_status_submitted,
	reviewed: m.apps_status_reviewed,
	shortlisted: m.apps_status_shortlisted,
	interview: m.apps_status_interview,
	offered: m.apps_status_offered,
	rejected: m.apps_status_rejected
};

export function statusLabel(s: ApplicationStatus): string {
	return LABELS[s]();
}

/** Badge look of an application status. */
export function statusVariant(
	s: ApplicationStatus
): 'default' | 'secondary' | 'outline' | 'destructive' {
	if (s === 'offered') return 'default';
	if (s === 'rejected') return 'destructive';
	if (s === 'submitted') return 'outline';
	return 'secondary';
}
