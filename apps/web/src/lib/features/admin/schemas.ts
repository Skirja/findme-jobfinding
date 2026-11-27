import { z } from 'zod';
import { m } from '#lib/paraglide/messages.js';
import { BLOG_CATEGORIES } from '#lib/features/blog/params.js';
import { isUuid } from './params';
import type {
	AdminContent,
	AdminPlan,
	ContentForm,
	ContentMetadata,
	ContentType,
	CreateContentRequest,
	CreatePlanRequest,
	PlanForm,
	ResolveReportRequest
} from './types';

/** `ModerationReason` and the verify note (contracts/openapi/admin/schemas.yaml): 1..500. */
export const REASON_MAX = 500;
/** `SuspendUserRequest.duration_days`: 1..365. */
export const DURATION_MIN = 1;
export const DURATION_MAX = 365;
/** The duration the suspend form starts with. */
export const DEFAULT_DURATION = 7;

/** Characters as the server counts them (code points; an emoji is one). */
export function charCount(s: string): number {
	return [...s].length;
}

/**
 * A required reason, mirroring `ModerationReason`: not blank after trimming and at most 500
 * characters as sent (the form sends it trimmed).
 */
const reason = z
	.string()
	.refine((s) => s.trim() !== '', { error: () => m.admin_v_reason_required() })
	.refine((s) => charCount(s.trim()) <= REASON_MAX, {
		error: () => m.admin_v_reason_long({ max: REASON_MAX })
	});

/** FR-704 `SuspendUserRequest`: a reason and a whole number of days in 1..365. */
export const suspendSchema = z.object({
	reason,
	duration_days: z
		.number({ error: () => m.admin_v_duration({ min: DURATION_MIN, max: DURATION_MAX }) })
		.int({ error: () => m.admin_v_duration({ min: DURATION_MIN, max: DURATION_MAX }) })
		.min(DURATION_MIN, {
			error: () => m.admin_v_duration({ min: DURATION_MIN, max: DURATION_MAX })
		})
		.max(DURATION_MAX, {
			error: () => m.admin_v_duration({ min: DURATION_MIN, max: DURATION_MAX })
		})
});

/** FR-705 `BanUserRequest`, FR-710 `RejectOrganizationRequest`: a required reason. */
export const reasonSchema = z.object({ reason });

/** FR-709 `VerifyOrganizationRequest`: an optional note of at most 500 characters. */
export const verifySchema = z.object({
	note: z.string().refine((s) => charCount(s.trim()) <= REASON_MAX, {
		error: () => m.admin_v_reason_long({ max: REASON_MAX })
	})
});

/** FR-713 `RemoveJobRequest`: flag or remove, a required reason, and the employer notice. */
export const removeJobSchema = z.object({
	action: z.enum(['flag', 'remove']),
	reason,
	notify_employer: z.boolean()
});

export type SuspendForm = z.infer<typeof suspendSchema>;
export type ReasonForm = z.infer<typeof reasonSchema>;
export type VerifyForm = z.infer<typeof verifySchema>;
export type RemoveJobForm = z.infer<typeof removeJobSchema>;

/** The suspend body as sent: the reason trimmed. */
export function suspendBody(f: SuspendForm) {
	return { reason: f.reason.trim(), duration_days: f.duration_days };
}

/** A ban or reject body as sent: the reason trimmed. */
export function reasonBody(f: ReasonForm) {
	return { reason: f.reason.trim() };
}

/** The verify body as sent: the note trimmed, and null when blank. */
export function verifyBody(f: VerifyForm) {
	const note = f.note.trim();
	return { note: note === '' ? null : note };
}

/** The remove body as sent (the contract's defaults are sent explicitly). */
export function removeJobBody(f: RemoveJobForm) {
	return { action: f.action, reason: f.reason.trim(), notify_employer: f.notify_employer };
}

// ---- S18 (ADR-0030) ----

/** `ResolveReportRequest.note`: at most 500 characters. */
export const NOTE_MAX = REASON_MAX;

/** Report actions that need a note (passed to Auth as the reason). */
const NOTE_REQUIRED: ReadonlySet<string> = new Set(['suspend_user', 'ban_user']);

/**
 * FR-715 `ResolveReportRequest`: an action, a note (required for suspend and ban) and, for
 * suspend, 1..365 days. The dialog offers only the actions of the report's target type.
 */
export const resolveReportSchema = z
	.object({
		// No action is preselected (campus-admin-05): "" until the admin picks one.
		action: z
			.enum(['', 'review', 'dismiss', 'warn', 'suspend_user', 'ban_user', 'remove_job', 'flag_job'])
			.refine((a) => a !== '', { error: () => m.admin_v_action_required() }),
		note: z.string().refine((s) => charCount(s.trim()) <= NOTE_MAX, {
			error: () => m.admin_v_reason_long({ max: NOTE_MAX })
		}),
		duration_days: z.number({
			error: () => m.admin_v_duration({ min: DURATION_MIN, max: DURATION_MAX })
		})
	})
	.superRefine((v, ctx) => {
		if (NOTE_REQUIRED.has(v.action) && v.note.trim() === '') {
			ctx.addIssue({ code: 'custom', path: ['note'], message: m.admin_v_note_required() });
		}
		const d = v.duration_days;
		if (
			v.action === 'suspend_user' &&
			(!Number.isInteger(d) || d < DURATION_MIN || d > DURATION_MAX)
		) {
			ctx.addIssue({
				code: 'custom',
				path: ['duration_days'],
				message: m.admin_v_duration({ min: DURATION_MIN, max: DURATION_MAX })
			});
		}
	});

// The input type: `action` is "" until one is chosen (the refine narrows only the output).
export type ResolveReportForm = z.input<typeof resolveReportSchema>;

/** The resolve form as it opens: no action, an empty note, the default suspension. */
export function resolveReportInitial(): ResolveReportForm {
	return { action: '', note: '', duration_days: DEFAULT_DURATION };
}

const DESTRUCTIVE_REPORT_ACTIONS: ReadonlySet<string> = new Set([
	'suspend_user',
	'ban_user',
	'remove_job'
]);

/** Actions that take something away from the target: shown with the destructive variant. */
export function isDestructiveReportAction(a: ResolveReportForm['action']): boolean {
	return DESTRUCTIVE_REPORT_ACTIONS.has(a);
}

/** The resolve body as sent: the note trimmed and left out when blank, days only for suspend. */
export function resolveReportBody(
	f: ResolveReportForm & { action: ResolveReportRequest['action'] }
): ResolveReportRequest {
	const note = f.note.trim();
	return {
		action: f.action,
		...(note ? { note } : {}),
		...(f.action === 'suspend_user' ? { duration_days: f.duration_days } : {})
	};
}

/** `PlanName` 1..50, `PlanSlug` ≤ 50, `PlanPrice` 0..1e9, days 1..3650, posts 1..100000. */
export const PLAN_NAME_MAX = 50;
export const PLAN_SLUG_MAX = 50;
export const PRICE_MAX = 1_000_000_000;
export const PLAN_DAYS_MAX = 3650;
export const POST_LIMIT_MAX = 100_000;
/** `PlanFeatures`: at most 20 lines of 1..100 characters. */
export const FEATURES_MAX = 20;
export const FEATURE_MAX = 100;

/** The slug of plans and content: lowercase words joined by single hyphens. */
export const SLUG = /^[a-z0-9]+(-[a-z0-9]+)*$/;

/** The feature lines of the textarea: trimmed, blank lines dropped. */
export function featureLines(text: string): string[] {
	return text
		.split(/\r?\n/)
		.map((l) => l.trim())
		.filter((l) => l !== '');
}

/** A required text: not blank after trimming and at most max characters as sent (trimmed). */
function requiredText(max: number) {
	return z
		.string()
		.refine((s) => s.trim() !== '', { error: () => m.admin_v_required() })
		.refine((s) => charCount(s.trim()) <= max, { error: () => m.admin_v_too_long({ max }) });
}

function slugText(max: number) {
	return z
		.string()
		.refine((s) => SLUG.test(s.trim()), { error: () => m.admin_v_slug() })
		.refine((s) => s.trim().length <= max, { error: () => m.admin_v_too_long({ max }) });
}

function whole(min: number, max: number) {
	const error = () => m.admin_v_between({ min, max });
	return z.number({ error }).int({ error }).min(min, { error }).max(max, { error });
}

/** FR-719 `CreatePlanRequest` / `UpdatePlanRequest`. */
export const planSchema = z.object({
	name: requiredText(PLAN_NAME_MAX),
	slug: slugText(PLAN_SLUG_MAX),
	price_idr: whole(0, PRICE_MAX),
	duration_days: whole(1, PLAN_DAYS_MAX),
	post_limit: whole(1, POST_LIMIT_MAX),
	is_featured_allowed: z.boolean(),
	is_sponsored_allowed: z.boolean(),
	has_analytics: z.boolean(),
	has_talent_pool: z.boolean(),
	features: z
		.string()
		.refine((s) => featureLines(s).length <= FEATURES_MAX, {
			error: () => m.admin_v_features_count({ max: FEATURES_MAX })
		})
		.refine((s) => featureLines(s).every((l) => charCount(l) <= FEATURE_MAX), {
			error: () => m.admin_v_feature_long({ max: FEATURE_MAX })
		}),
	is_active: z.boolean()
});

/** The editor's start: the contract defaults for a new plan, or the plan as it is. */
export function planForm(p: AdminPlan | null): PlanForm {
	if (!p) {
		return {
			name: '',
			slug: '',
			price_idr: 0,
			duration_days: 30,
			post_limit: 1,
			is_featured_allowed: false,
			is_sponsored_allowed: false,
			has_analytics: false,
			has_talent_pool: false,
			features: '',
			is_active: true
		};
	}
	return {
		name: p.name,
		slug: p.slug,
		price_idr: p.price_idr,
		duration_days: p.duration_days,
		post_limit: p.post_limit,
		is_featured_allowed: p.is_featured_allowed,
		is_sponsored_allowed: p.is_sponsored_allowed,
		has_analytics: p.has_analytics,
		has_talent_pool: p.has_talent_pool,
		features: p.features.join('\n'),
		is_active: p.is_active
	};
}

/** The plan body as sent (create and update send every field). */
export function planBody(f: PlanForm): CreatePlanRequest {
	return {
		name: f.name.trim(),
		slug: f.slug.trim(),
		price_idr: f.price_idr,
		duration_days: f.duration_days,
		post_limit: f.post_limit,
		is_featured_allowed: f.is_featured_allowed,
		is_sponsored_allowed: f.is_sponsored_allowed,
		has_analytics: f.has_analytics,
		has_talent_pool: f.has_talent_pool,
		features: featureLines(f.features),
		is_active: f.is_active
	};
}

/** `ContentSlug` ≤ 255, `ContentTitle` 1..255, `ContentBody` 1..100000. */
export const CONTENT_SLUG_MAX = 255;
export const CONTENT_TITLE_MAX = 255;
export const CONTENT_BODY_MAX = 100_000;
/** `ContentMetadata`: seo_title ≤ 255, seo_description ≤ 500, og_image https ≤ 500. */
export const SEO_TITLE_MAX = 255;
export const SEO_DESCRIPTION_MAX = 500;
export const OG_IMAGE_MAX = 500;

function optionalText(max: number) {
	return z.string().refine((s) => charCount(s.trim()) <= max, {
		error: () => m.admin_v_too_long({ max })
	});
}

function isHttpsUrl(s: string): boolean {
	if (!s.startsWith('https://')) return false;
	try {
		return new URL(s).protocol === 'https:';
	} catch {
		return false;
	}
}

/** FR-720 `CreateContentRequest` / `UpdateContentRequest`. */
export const contentSchema = z.object({
	slug: slugText(CONTENT_SLUG_MAX),
	title: requiredText(CONTENT_TITLE_MAX),
	body: z
		.string()
		.refine((s) => s.trim() !== '', { error: () => m.admin_v_required() })
		.refine((s) => charCount(s) <= CONTENT_BODY_MAX, {
			error: () => m.admin_v_too_long({ max: CONTENT_BODY_MAX })
		}),
	type: z.enum(['page', 'blog', 'faq', 'terms', 'privacy']),
	status: z.enum(['draft', 'published', 'archived']),
	parent_id: z.string().refine((s) => s.trim() === '' || isUuid(s.trim()), {
		error: () => m.admin_v_parent()
	}),
	seo_title: optionalText(SEO_TITLE_MAX),
	seo_description: optionalText(SEO_DESCRIPTION_MAX),
	og_image: z
		.string()
		.refine((s) => s.trim() === '' || isHttpsUrl(s.trim()), { error: () => m.admin_v_https() })
		.refine((s) => s.trim().length <= OG_IMAGE_MAX, {
			error: () => m.admin_v_too_long({ max: OG_IMAGE_MAX })
		}),
	category: z.union([z.literal(''), z.enum(BLOG_CATEGORIES)]).default('')
});

/** Only blog items carry a category (ADR-0031 §2). */
export function contentHasCategory(type: ContentType): boolean {
	return type === 'blog';
}

/** The editor's start: a draft page, or the item as it is. */
export function contentForm(c: AdminContent | null): ContentForm {
	return {
		slug: c?.slug ?? '',
		title: c?.title ?? '',
		body: c?.body ?? '',
		type: c?.type ?? 'page',
		status: c?.status ?? 'draft',
		parent_id: c?.parent_id ?? '',
		seo_title: c?.metadata.seo_title ?? '',
		seo_description: c?.metadata.seo_description ?? '',
		og_image: c?.metadata.og_image ?? '',
		category: c?.metadata.category ?? ''
	};
}

/**
 * The content body as sent (create and update send every field): text trimmed, the parent
 * null when blank (an update then removes it), and only the metadata fields that are set
 * (`metadata` replaces the whole object).
 */
export function contentBody(f: ContentForm): CreateContentRequest {
	const parent = f.parent_id.trim().toLowerCase();
	const metadata: ContentMetadata = {};
	const seoTitle = f.seo_title.trim();
	const seoDescription = f.seo_description.trim();
	const ogImage = f.og_image.trim();
	if (seoTitle) metadata.seo_title = seoTitle;
	if (seoDescription) metadata.seo_description = seoDescription;
	if (ogImage) metadata.og_image = ogImage;
	if (f.category && contentHasCategory(f.type)) metadata.category = f.category;
	return {
		slug: f.slug.trim(),
		title: f.title.trim(),
		body: f.body,
		type: f.type,
		status: f.status,
		parent_id: parent === '' ? null : parent,
		metadata
	};
}
