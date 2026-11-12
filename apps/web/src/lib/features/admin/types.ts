import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type AdminDashboard = S['AdminDashboard'];
export type AdminUser = S['AdminUser'];
export type AdminUserRole = S['AdminUserRole'];
export type AdminUserStatus = S['AdminUserStatus'];
export type AdminOrganization = S['AdminOrganization'];
export type AdminOrganizationType = S['AdminOrganizationType'];
export type AdminJob = S['AdminJob'];
export type AdminModerationStatus = S['AdminModerationStatus'];
export type ModerationLog = S['ModerationLog'];
export type ModerationAction = S['ModerationAction'];
export type ModerationEntityType = S['ModerationEntityType'];
export type PageMeta = S['PageMeta'];

/** The `status` filter of `GET /admin/users`: the account statuses plus `deleted`. */
export type UserStatusFilter = AdminUserStatus | 'deleted';

/** The `sort` of `GET /admin/users`. */
export type UserSort = 'created_at:desc' | 'created_at:asc' | 'last_login_at:desc' | 'email:asc';

/** A page of an admin table. */
export interface AdminPage<T> {
	items: T[];
	meta: PageMeta;
}

/** The filters of the user table (FR-702), kept in the URL query. */
export interface UserFilter {
	role: AdminUserRole | null;
	status: UserStatusFilter | null;
	q: string;
	sort: UserSort;
	page: number;
}

/** The filters of the verification queue (FR-708). */
export interface OrganizationFilter {
	type: AdminOrganizationType | null;
	page: number;
}

/** The filters of the job moderation queue (FR-711). */
export interface JobFilter {
	status: AdminModerationStatus | null;
	organizationId: string;
	page: number;
}

/** The filters of the moderation log (FR-721). */
export interface LogFilter {
	action: ModerationAction | null;
	entityType: ModerationEntityType | null;
	adminId: string;
	entityId: string;
	page: number;
}

/** The account actions of FR-704..FR-707. */
export type UserAction = 'suspend' | 'ban' | 'restore' | 'delete';
