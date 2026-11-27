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
	/** The acting admin's email (U6, campus-admin-08); "" for none. */
	adminEmail: string;
	entityId: string;
	page: number;
}

/** The account actions of FR-704..FR-707. */
export type UserAction = 'suspend' | 'ban' | 'restore' | 'delete';

// ---- S18 (ADR-0030) ----

export type AdminReport = S['AdminReport'];
export type ReportStatus = S['ReportStatus'];
export type ReportTargetType = S['ReportTargetType'];
export type ReportReason = S['ReportReason'];
export type ReportTargetResolution = S['ReportTargetResolution'];
export type ReportAction = S['ReportAction'];
export type ResolveReportRequest = S['ResolveReportRequest'];
export type AdminGrowth = S['AdminGrowth'];
export type AnalyticsMetric = S['AnalyticsMetric'];
export type AnalyticsPoint = S['AnalyticsPoint'];
export type PlatformAnalytics = S['PlatformAnalytics'];
export type AdminSubscription = S['AdminSubscription'];
export type AdminSubscriptionStatus = S['AdminSubscriptionStatus'];
export type AdminTransaction = S['AdminTransaction'];
export type AdminTransactionStatus = S['AdminTransactionStatus'];
export type AdminPaymentMethod = S['AdminPaymentMethod'];
export type AdminTransactionPurpose = S['AdminTransactionPurpose'];
export type AdminPlan = S['AdminPlan'];
export type CreatePlanRequest = S['CreatePlanRequest'];
export type DeletePlanResult = S['DeletePlanResult'];
export type AdminContent = S['AdminContent'];
export type AdminContentSummary = S['AdminContentSummary'];
export type ContentType = S['ContentType'];
export type ContentStatus = S['ContentStatus'];
export type ContentMetadata = S['ContentMetadata'];
export type CreateContentRequest = S['CreateContentRequest'];
export type BlogCategory = S['BlogCategory'];

/** The filters of the report queue (FR-714). */
export interface ReportFilter {
	status: ReportStatus | null;
	targetType: ReportTargetType | null;
	page: number;
}

/** The metric and inclusive UTC day range of the analytics page (FR-716). */
export interface AnalyticsFilter {
	metric: AnalyticsMetric;
	start: string;
	end: string;
}

/** The filters of the subscription table (FR-717). */
export interface SubscriptionFilter {
	status: AdminSubscriptionStatus | null;
	planId: string;
	organizationId: string;
	page: number;
}

/** The filters of the transaction table (FR-718); `from`/`to` are UTC days or "". */
export interface TransactionFilter {
	status: AdminTransactionStatus | null;
	method: AdminPaymentMethod | null;
	organizationId: string;
	from: string;
	to: string;
	page: number;
}

/** The filters of the CMS list (FR-720). */
export interface ContentFilter {
	type: ContentType | null;
	status: ContentStatus | null;
	q: string;
	page: number;
}

/** The plan editor's form (FR-719): the features as one line each. */
export interface PlanForm {
	name: string;
	slug: string;
	price_idr: number;
	duration_days: number;
	post_limit: number;
	is_featured_allowed: boolean;
	is_sponsored_allowed: boolean;
	has_analytics: boolean;
	has_talent_pool: boolean;
	features: string;
	is_active: boolean;
}

/** The content editor's form (FR-720): metadata flattened, "" for an unset field. */
export interface ContentForm {
	slug: string;
	title: string;
	body: string;
	type: ContentType;
	status: ContentStatus;
	parent_id: string;
	seo_title: string;
	seo_description: string;
	og_image: string;
	/** The blog category (ADR-0031 §2); "" for none. Sent only for blog items. */
	category: BlogCategory | '';
}
