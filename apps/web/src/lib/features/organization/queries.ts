import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { api, isApiError } from '#lib/api/index.js';
import { shouldRetry } from '#lib/api/query.js';
import { mailLocaleHeaders } from '#lib/features/auth/locale.js';
import type {
	AcademicMetadata,
	CultureUpdate,
	Invitation,
	InviteRole,
	Member,
	Organization,
	OrganizationCreate,
	OrganizationUpdate,
	PublicOrganization
} from './types';
import { uploadImage, type ImageKind } from './upload';

export const orgKeys = {
	all: ['organization'] as const,
	mine: ['organization', 'me'] as const,
	members: ['organization', 'members'] as const,
	invitations: ['organization', 'invitations'] as const,
	public: (slug: string) => ['organization', 'public', slug] as const
};

/** Logo and photo URLs are presigned for 5 minutes (TDD §5.5); refetch before they expire. */
export const URL_REFRESH_MS = 4 * 60_000;

/** `ORGANIZATION_NOT_FOUND` means "no organization yet" (onboarding), never retried. */
export function isNoOrganization(err: unknown): boolean {
	return isApiError(err) && err.code === 'ORGANIZATION_NOT_FOUND';
}

function data<T>(res: { data?: { data: T } }): T {
	if (!res.data) throw new Error('empty organization response');
	return res.data.data;
}

/**
 * Whether the caller has no organization, as last answered, for `$derived.by`. A refetch of a
 * query without data is pending again until its answer (TanStack Query v5 clears the error), so
 * `isNoOrganization(org.error)` alone would swap the setup prompt for a skeleton on every
 * refetch, and a prompt mounted again refetches on mount: a request loop that ends in 429.
 */
export function lastNoOrganization(org: {
	readonly isError: boolean;
	readonly error: unknown;
	readonly data?: unknown;
}): () => boolean {
	let missing = false;
	return () => {
		if (org.isError) missing = isNoOrganization(org.error);
		else if (org.data !== undefined) missing = false;
		return missing;
	};
}

/** `GET /organizations/me`. */
export function createMyOrganizationQuery() {
	return createQuery(() => ({
		queryKey: orgKeys.mine,
		queryFn: async (): Promise<Organization> => data(await api.GET('/organizations/me')),
		retry: (count: number, err: unknown) => !isNoOrganization(err) && shouldRetry(count, err),
		refetchInterval: URL_REFRESH_MS,
		refetchOnWindowFocus: true
	}));
}

/** Every mutation that returns the organization stores it in the cache. */
function orgMutation<V>(fn: (v: V) => Promise<Organization>) {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: fn,
		onSuccess: (o: Organization) => client.setQueryData(orgKeys.mine, o)
	}));
}

/** `POST /organizations/me` (FR-221). */
export function createCreateOrganization() {
	return orgMutation(async (body: OrganizationCreate) =>
		data(await api.POST('/organizations/me', { body }))
	);
}

/** `PATCH /organizations/me`. */
export function createUpdateOrganization() {
	return orgMutation(async (body: OrganizationUpdate) =>
		data(await api.PATCH('/organizations/me', { body }))
	);
}

/** `PATCH /organizations/me/culture` (FR-224, company). */
export function createUpdateCulture() {
	return orgMutation(async (body: CultureUpdate) =>
		data(await api.PATCH('/organizations/me/culture', { body }))
	);
}

/** `PATCH /organizations/me/academic` (FR-224, campus). */
export function createUpdateAcademic() {
	return orgMutation(async (body: AcademicMetadata) =>
		data(await api.PATCH('/organizations/me/academic', { body }))
	);
}

/** `POST /organizations/me/verification-request` (FR-228). */
export function createRequestVerification() {
	return orgMutation(async () => data(await api.POST('/organizations/me/verification-request')));
}

/** Logo or photo: presign → upload → confirm (FR-222, FR-223). */
export function createImageUpload(kind: ImageKind) {
	return orgMutation(async (v: { file: File; onProgress?: (f: number) => void }) => {
		const key = await uploadImage(kind, v.file, v.onProgress);
		const body = { object_key: key };
		return kind === 'logo'
			? data(await api.POST('/organizations/me/logo', { body }))
			: data(await api.POST('/organizations/me/photos', { body }));
	});
}

/** `DELETE /organizations/me/photos/{photo_id}`. */
export function createDeletePhoto() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (id: string) => {
			await api.DELETE('/organizations/me/photos/{photo_id}', {
				params: { path: { photo_id: id } }
			});
		},
		onSettled: () => client.invalidateQueries({ queryKey: orgKeys.mine })
	}));
}

/** `GET /organizations/me/members`. */
export function createMembersQuery() {
	return createQuery(() => ({
		queryKey: orgKeys.members,
		queryFn: async (): Promise<Member[]> => data(await api.GET('/organizations/me/members'))
	}));
}

/** `GET /organizations/me/invitations`; managers only, so the caller enables it. */
export function createInvitationsQuery(enabled: () => boolean) {
	return createQuery(() => ({
		queryKey: orgKeys.invitations,
		queryFn: async (): Promise<Invitation[]> =>
			data(await api.GET('/organizations/me/invitations')),
		enabled: enabled()
	}));
}

/** `POST /organizations/me/members`: the email goes out in the UI language (FR-226). */
export function createInvite() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (body: { email: string; role: InviteRole }) =>
			data(await api.POST('/organizations/me/members', { body, headers: mailLocaleHeaders() })),
		onSettled: () => client.invalidateQueries({ queryKey: orgKeys.invitations })
	}));
}

/** `DELETE /organizations/me/invitations/{invitation_id}`. */
export function createRevokeInvitation() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (id: string) => {
			await api.DELETE('/organizations/me/invitations/{invitation_id}', {
				params: { path: { invitation_id: id } }
			});
		},
		onSettled: () => client.invalidateQueries({ queryKey: orgKeys.invitations })
	}));
}

/** `DELETE /organizations/me/members/{member_id}` (FR-227). */
export function createRemoveMember() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (id: string) => {
			await api.DELETE('/organizations/me/members/{member_id}', {
				params: { path: { member_id: id } }
			});
		},
		onSettled: () => client.invalidateQueries({ queryKey: orgKeys.members })
	}));
}

/** `POST /organizations/invitations/accept` (FR-226). */
export function createAcceptInvitation() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (token: string) =>
			data(await api.POST('/organizations/invitations/accept', { body: { token } })),
		onSuccess: (o: Organization) => {
			client.setQueryData(orgKeys.mine, o);
			return client.invalidateQueries({ queryKey: orgKeys.members });
		}
	}));
}

/** `GET /organizations/by-slug/{slug}` (FR-225); public. */
export function createPublicOrganizationQuery(slug: () => string) {
	return createQuery(() => ({
		queryKey: orgKeys.public(slug()),
		queryFn: async (): Promise<PublicOrganization> =>
			data(await api.GET('/organizations/by-slug/{slug}', { params: { path: { slug: slug() } } })),
		refetchInterval: URL_REFRESH_MS
	}));
}
