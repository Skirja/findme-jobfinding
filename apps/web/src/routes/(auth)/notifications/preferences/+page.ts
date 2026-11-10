import { requireRole } from '#lib/guards.js';
import type { PageLoad } from './$types';

// Every role has an inbox (FR-901); anonymous visitors go to /login (TDD §7.2).
export const load: PageLoad = ({ url }) =>
	requireRole(url, 'seeker', 'employer', 'campus', 'admin');
