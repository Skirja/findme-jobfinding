import { m } from '#lib/paraglide/messages.js';
import type { AffiliationStatus } from './types';

export const STATUSES = [
	'pending',
	'verified',
	'rejected'
] as const satisfies readonly AffiliationStatus[];

export function statusLabel(s: AffiliationStatus): string {
	switch (s) {
		case 'pending':
			return m.campus_status_pending();
		case 'verified':
			return m.campus_status_verified();
		case 'rejected':
			return m.campus_status_rejected();
	}
}

export function statusVariant(s: AffiliationStatus): 'default' | 'secondary' | 'destructive' {
	if (s === 'verified') return 'default';
	return s === 'rejected' ? 'destructive' : 'secondary';
}
