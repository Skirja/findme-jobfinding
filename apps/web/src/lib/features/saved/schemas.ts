import { z } from 'zod';
import { m } from '#lib/paraglide/messages.js';
import { FREQUENCIES } from './filters';

/** The name limit of `SavedSearchCreate` (contracts/openapi/job/saved.yaml). */
export const NAME_MAX = 100;

/**
 * The saved-search form (FR-354, FR-356), mirroring `SavedSearchCreate` / `SavedSearchUpdate`:
 * a name of 1–100 characters (blank is refused, as the server trims it) and an alert frequency.
 * The filters come from the search page and are checked by the server again.
 */
export const savedSearchSchema = z.object({
	name: z
		.string()
		.trim()
		.min(1, { error: () => m.saved_v_name_required() })
		.refine((s) => [...s].length <= NAME_MAX, {
			error: () => m.saved_v_name_long({ max: NAME_MAX })
		}),
	alert_frequency: z.enum(FREQUENCIES)
});

export type SavedSearchForm = z.infer<typeof savedSearchSchema>;
