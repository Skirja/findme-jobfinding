import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import type {
	Notification,
	NotificationListParams,
	NotificationPage,
	NotificationPreferences,
	NotificationPreferencesUpdate
} from './types';

export const notificationKeys = {
	all: ['notifications'] as const,
	list: (p: NotificationListParams) => ['notifications', 'list', p] as const,
	unread: (userId: string | null) => ['notifications', 'unread', userId] as const,
	preferences: ['notifications', 'preferences'] as const
};

/** In-app notifications are polled, never pushed (API §11): every 30 s and on focus. */
export const POLL_MS = 30_000;

function data<T>(res: { data?: { data: T } }): T {
	if (!res.data) throw new Error('empty notification response');
	return res.data.data;
}

/** The query string of a list request; `all` and no type send no filter. */
export function listQuery(p: NotificationListParams) {
	return {
		...(p.read === 'all' ? {} : { is_read: p.read === 'read' }),
		...(p.type ? { type: p.type } : {}),
		page: p.page,
		per_page: p.perPage
	};
}

/** `GET /notifications` with filters and paging (FR-902). */
export function createNotificationsQuery(params: () => NotificationListParams) {
	return createQuery(() => {
		const p = params();
		return {
			queryKey: notificationKeys.list(p),
			queryFn: async (): Promise<NotificationPage> => {
				const res = await api.GET('/notifications', { params: { query: listQuery(p) } });
				if (!res.data) throw new Error('empty notification response');
				return { items: res.data.data, meta: res.data.meta };
			},
			refetchInterval: POLL_MS,
			refetchOnWindowFocus: true,
			// Paging keeps the current page on screen while the next one loads; a new filter
			// never shows the old filter's items.
			placeholderData: (
				prev: NotificationPage | undefined,
				prevQuery?: { queryKey: readonly unknown[] }
			) => (prevQuery && sameFilter(prevQuery.queryKey[2], p) ? prev : undefined)
		};
	});
}

/** Whether a list query key's params hold the same filter as p (any page). */
export function sameFilter(key: unknown, p: NotificationListParams): boolean {
	if (typeof key !== 'object' || key === null) return false;
	const k = key as Partial<NotificationListParams>;
	return k.read === p.read && k.type === p.type && k.perPage === p.perPage;
}

/**
 * The unread count of the bell: the smallest page of the list, polled (FR-902). The bell stays
 * mounted across sign-out and sign-in, while the account switch clears the cache, so the key
 * carries the user ID: a new account gets a fresh query at once instead of a removed one.
 */
export function createUnreadCountQuery(userId: () => string | null | undefined) {
	// userId is undefined while the session is still unknown (bootstrap) and null when signed
	// out. The warm-up starts only when a signed-out visitor becomes a user (a sign-in or a
	// registration): not when a page load restores the session, nor when the options merely
	// re-evaluate (the session's user object can be replaced in place).
	let warm: { id: string | null | undefined; since: number } = { id: undefined, since: 0 };
	return createQuery(() => {
		const id = userId();
		if (id !== warm.id) warm = { id, since: warm.id === null && id ? Date.now() : 0 };
		const since = warm.since;
		return {
			queryKey: notificationKeys.unread(id ?? null),
			queryFn: async (): Promise<number> => {
				const res = await api.GET('/notifications', {
					params: { query: { is_read: false, per_page: 1 } }
				});
				if (!res.data) throw new Error('empty notification response');
				return res.data.meta.unread_count;
			},
			enabled: id != null,
			refetchInterval: () => bellPollMs(since, Date.now()),
			refetchOnWindowFocus: true
		};
	});
}

/** The bell's fast-poll warm-up after a sign-in, and its interval. */
export const WARMUP_MS = 30_000;
export const WARMUP_POLL_MS = 3_000;

/**
 * How often the bell polls. Notifications are created asynchronously by event consumers, so
 * the welcome of a new account lands a few seconds after registering: the bell polls every
 * 3 s for the first 30 s of a session, then every 30 s (API §11).
 */
export function bellPollMs(since: number, now: number): number {
	return now - since < WARMUP_MS ? WARMUP_POLL_MS : POLL_MS;
}

/** Every mutation refreshes the lists and the bell. */
function inboxMutation<V, R>(fn: (v: V) => Promise<R>) {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: fn,
		onSettled: () => client.invalidateQueries({ queryKey: notificationKeys.all })
	}));
}

/** `POST /notifications/{id}/read` (FR-903). */
export function createMarkRead() {
	return inboxMutation(async (id: string): Promise<Notification> =>
		data(
			await api.POST('/notifications/{notification_id}/read', {
				params: { path: { notification_id: id } }
			})
		)
	);
}

/** `POST /notifications/read-all` (FR-904); resolves to the number marked. */
export function createMarkAllRead() {
	return inboxMutation(
		async (): Promise<number> => data(await api.POST('/notifications/read-all')).updated
	);
}

/** `DELETE /notifications/{id}` (FR-905). */
export function createDeleteNotification() {
	return inboxMutation(async (id: string): Promise<void> => {
		await api.DELETE('/notifications/{notification_id}', {
			params: { path: { notification_id: id } }
		});
	});
}

/** `GET /notifications/preferences` (FR-907). */
export function createPreferencesQuery() {
	return createQuery(() => ({
		queryKey: notificationKeys.preferences,
		queryFn: async (): Promise<NotificationPreferences> =>
			data(await api.GET('/notifications/preferences'))
	}));
}

/** `PATCH /notifications/preferences` (FR-907). */
export function createUpdatePreferences() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (body: NotificationPreferencesUpdate): Promise<NotificationPreferences> =>
			data(await api.PATCH('/notifications/preferences', { body })),
		onSuccess: (p: NotificationPreferences) => client.setQueryData(notificationKeys.preferences, p)
	}));
}
