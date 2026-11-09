import { redirectIfSignedIn } from '#lib/features/auth/navigation.js';
import type { PageLoad } from './$types';

// A signed-in user changes the password on /account instead.
export const load: PageLoad = ({ url }) => redirectIfSignedIn(url);
