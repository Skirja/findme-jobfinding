import { requireRole } from '#lib/guards.js';
import type { LayoutLoad } from './$types';

// Chat is between seekers and employers (TDD §5.2); anonymous visitors go to /login.
export const load: LayoutLoad = ({ url }) => requireRole(url, 'seeker', 'employer');
