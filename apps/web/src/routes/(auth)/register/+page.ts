import { redirectIfSignedIn } from '#lib/features/auth/navigation.js';
import type { PageLoad } from './$types';

export const load: PageLoad = ({ url }) => redirectIfSignedIn(url);
