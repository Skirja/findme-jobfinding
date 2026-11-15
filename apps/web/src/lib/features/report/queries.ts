import { createMutation, createQuery } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import { orgKeys } from '#lib/features/organization/queries.js';
import type { Organization } from '#lib/features/organization/types.js';
import type { CreateReportRequest, Report } from './types';

/** `POST /reports` (ADR-0030 §1), any signed-in role. */
export function createReport() {
	return createMutation(() => ({
		mutationFn: async (body: CreateReportRequest): Promise<Report> => {
			const res = await api.POST('/reports', { body });
			if (!res.data) throw new Error('empty report response');
			return res.data.data;
		}
	}));
}

/**
 * The organization of an employer or campus viewer (`GET /organizations/me`, shared with the
 * organization pages' cache), so its own organization and jobs are not offered "Report".
 * A viewer without an organization answers null.
 */
export function createViewerOrganizationQuery(enabled: () => boolean) {
	return createQuery(() => ({
		queryKey: orgKeys.mine,
		queryFn: async (): Promise<Organization> => {
			const res = await api.GET('/organizations/me');
			if (!res.data) throw new Error('empty organization response');
			return res.data.data;
		},
		enabled: enabled(),
		retry: false
	}));
}
