import { requireRole } from '#lib/guards.js';
import type { LayoutLoad } from './$types';

export const load: LayoutLoad = ({ url }) => requireRole(url, 'employer');
