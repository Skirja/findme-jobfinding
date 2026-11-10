import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type Notification = S['Notification'];
export type NotificationType = S['NotificationType'];
export type NotificationListMeta = S['NotificationListMeta'];
export type NotificationPreferences = S['NotificationPreferences'];
export type NotificationPreferencesUpdate = S['NotificationPreferencesUpdate'];

/** The six notification types (FR-901), in display order. */
export const notificationTypes: readonly NotificationType[] = [
	'application_status',
	'job_alert',
	'message',
	'system',
	'payment',
	'organization_verified'
];

/** Read-state filter of the notification center. */
export type ReadFilter = 'all' | 'unread' | 'read';

/** One page request of `GET /notifications` (FR-902). */
export interface NotificationListParams {
	read: ReadFilter;
	type: NotificationType | null;
	page: number;
	perPage: number;
}

/** A page of notifications with its meta. */
export interface NotificationPage {
	items: Notification[];
	meta: NotificationListMeta;
}
