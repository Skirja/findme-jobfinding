import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import type { components } from '#lib/api/schema.js';

export type AuthSession = components['schemas']['Session'];

const sessionsKey = ['auth', 'sessions'] as const;

/** `GET /auth/sessions` (FR-119). */
export function createSessionsQuery() {
	return createQuery(() => ({
		queryKey: sessionsKey,
		queryFn: async (): Promise<AuthSession[]> => {
			const { data } = await api.GET('/auth/sessions');
			return data?.data ?? [];
		}
	}));
}

/** `DELETE /auth/sessions/{session_id}` (FR-119). */
export function createRevokeSession() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (id: string) => {
			await api.DELETE('/auth/sessions/{session_id}', { params: { path: { session_id: id } } });
		},
		onSettled: () => client.invalidateQueries({ queryKey: sessionsKey })
	}));
}

/** `POST /auth/sessions/revoke-all` (FR-120); resolves to the number signed out. */
export function createRevokeAllSessions() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (): Promise<number> => {
			const { data } = await api.POST('/auth/sessions/revoke-all');
			return data?.data.revoked ?? 0;
		},
		onSettled: () => client.invalidateQueries({ queryKey: sessionsKey })
	}));
}

/** Short human labels for a user agent, without fingerprinting detail. */
export function deviceLabel(userAgent: string | null): string | null {
	if (!userAgent) return null;
	const browser = /Edg\//.test(userAgent)
		? 'Edge'
		: /Firefox\//.test(userAgent)
			? 'Firefox'
			: /Chrome\//.test(userAgent)
				? 'Chrome'
				: /Safari\//.test(userAgent)
					? 'Safari'
					: null;
	const os = /Android/.test(userAgent)
		? 'Android'
		: /iPhone|iPad/.test(userAgent)
			? 'iOS'
			: /Windows/.test(userAgent)
				? 'Windows'
				: /Mac OS X/.test(userAgent)
					? 'macOS'
					: /Linux/.test(userAgent)
						? 'Linux'
						: null;
	if (!browser && !os) return null;
	return [browser, os].filter(Boolean).join(' · ');
}
