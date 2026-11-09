import { requireRole } from '#lib/guards.js';
import type { PageLoad } from './$types';

// Any signed-in role; anonymous visitors go to /login (TDD §7.2).
export const load: PageLoad = ({ url }) =>
	requireRole(url, 'seeker', 'employer', 'campus', 'admin');
