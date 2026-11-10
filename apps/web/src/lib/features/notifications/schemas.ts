import { z } from 'zod';
import type { NotificationPreferences, NotificationPreferencesUpdate } from './types';

/** Mirrors `NotificationPreferences` (FR-907): five booleans, all required in the form. */
export const preferencesSchema = z.object({
	email_notifications: z.boolean(),
	application_status: z.boolean(),
	job_alerts: z.boolean(),
	messages: z.boolean(),
	system: z.boolean()
});

export type PreferencesForm = z.infer<typeof preferencesSchema>;

export const preferenceKeys = [
	'email_notifications',
	'application_status',
	'job_alerts',
	'messages',
	'system'
] as const satisfies readonly (keyof PreferencesForm)[];

/** The PATCH body: only the toggles that changed (`minProperties: 1`), or null when none did. */
export function preferencesPatch(
	before: NotificationPreferences,
	after: PreferencesForm
): NotificationPreferencesUpdate | null {
	const patch: NotificationPreferencesUpdate = {};
	for (const k of preferenceKeys) {
		if (before[k] !== after[k]) patch[k] = after[k];
	}
	return Object.keys(patch).length > 0 ? patch : null;
}
