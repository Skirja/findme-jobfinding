import ArrowLeftRightIcon from '@lucide/svelte/icons/arrow-left-right';
import BellIcon from '@lucide/svelte/icons/bell';
import BookmarkIcon from '@lucide/svelte/icons/bookmark';
import BriefcaseIcon from '@lucide/svelte/icons/briefcase';
import BuildingIcon from '@lucide/svelte/icons/building-2';
import ChartColumnIcon from '@lucide/svelte/icons/chart-column';
import ClipboardCheckIcon from '@lucide/svelte/icons/clipboard-check';
import ClipboardListIcon from '@lucide/svelte/icons/clipboard-list';
import CompassIcon from '@lucide/svelte/icons/compass';
import CreditCardIcon from '@lucide/svelte/icons/credit-card';
import FileSearchIcon from '@lucide/svelte/icons/file-search';
import FileTextIcon from '@lucide/svelte/icons/file-text';
import FlagIcon from '@lucide/svelte/icons/flag';
import GraduationCapIcon from '@lucide/svelte/icons/graduation-cap';
import HouseIcon from '@lucide/svelte/icons/house';
import LayoutDashboardIcon from '@lucide/svelte/icons/layout-dashboard';
import MessageCircleIcon from '@lucide/svelte/icons/message-circle';
import NewspaperIcon from '@lucide/svelte/icons/newspaper';
import PackageIcon from '@lucide/svelte/icons/package';
import PlusIcon from '@lucide/svelte/icons/plus';
import ReceiptIcon from '@lucide/svelte/icons/receipt';
import ScrollTextIcon from '@lucide/svelte/icons/scroll-text';
import SearchIcon from '@lucide/svelte/icons/search';
import SettingsIcon from '@lucide/svelte/icons/settings';
import ShieldCheckIcon from '@lucide/svelte/icons/shield-check';
import SparklesIcon from '@lucide/svelte/icons/sparkles';
import StarIcon from '@lucide/svelte/icons/star';
import UserIcon from '@lucide/svelte/icons/user';
import UserPlusIcon from '@lucide/svelte/icons/user-plus';
import UserRoundSearchIcon from '@lucide/svelte/icons/user-round-search';
import UsersIcon from '@lucide/svelte/icons/users';
import { m } from '#lib/paraglide/messages.js';
import { deLocalizeHref, localizeHref } from '#lib/paraglide/runtime.js';
import type { Role } from '#lib/session.svelte.js';

export type { Role };

/**
 * The static type of an app path built at runtime (localized, or carrying `?next=`).
 * `$app/types` `Path` is a union of every route; once it passes about 24 routes TypeScript
 * can no longer match `resolve(...args)` against a value of that union, and every
 * `resolve(localized(...))` fails to typecheck. Such a path (for example `/en/about`) is not
 * a route ID anyway, so it is typed as one parameterless route ID that `resolve()` accepts:
 * the root page. At runtime `resolve()` only prefixes the base path to the value.
 */
export type LocalizedPath = '/(marketing)';

/**
 * A path in the current locale (`/about` becomes `/en/about` when browsing in English).
 * Pass the result to `resolve()` from `$app/paths` in `href`s.
 */
export function localized(path: string): LocalizedPath {
	return localizeHref(path) as LocalizedPath;
}

/** A lucide icon component. */
export type NavIcon = typeof HouseIcon;

/** One destination of the role navigation (design §B.2). */
export type NavItem = {
	id: string;
	/** Unlocalized app path of an existing route. */
	href: string;
	icon: NavIcon;
	label: () => string;
	/**
	 * The label shown where space is tight (bottom bar, collapsed rail). It is always part of
	 * `label`, which stays the accessible name (WCAG 2.5.3).
	 */
	short?: () => string;
	/** An unread count from an existing query. */
	badge?: 'messages' | 'notifications';
	/** One of the (at most four) bottom-bar items. */
	bar?: true;
};

export type NavGroup = { id: string; label?: () => string; items: NavItem[] };

/**
 * A quick action of the FAB menu: a link with an icon. `managers` marks an action only the
 * members who manage the organization can take (inviting members, FR-226), so the menu offers
 * it to them only.
 */
export type NavFabAction = { href: string; icon: NavIcon; label: () => string; managers?: true };

/**
 * The primary action of a role: the extended FAB in the rail, the floating FAB on compact.
 * `more` lists the other quick actions the compact FAB opens as a menu beside it (design doc
 * §Z "FAB menu", employer only).
 */
export type NavFab = { href: string; icon: NavIcon; label: () => string; more?: NavFabAction[] };

const messages: NavItem = {
	id: 'messages',
	href: '/messages',
	icon: MessageCircleIcon,
	label: m.shell_nav_messages,
	badge: 'messages',
	bar: true
};

const NAV: Record<Role, NavGroup[]> = {
	seeker: [
		{
			id: 'main',
			label: m.shell_nav_group_main,
			items: [
				{ id: 'home', href: '/seeker', icon: HouseIcon, label: m.shell_nav_dashboard, bar: true },
				{
					id: 'jobs',
					href: '/jobs',
					icon: SearchIcon,
					label: m.shell_nav_find_jobs,
					short: m.shell_nav_find_short,
					bar: true
				},
				{
					id: 'applications',
					href: '/seeker/applications',
					icon: FileTextIcon,
					label: m.shell_nav_applications,
					bar: true
				},
				// The saved searches are a tab of the "Tersimpan" page (ADR-0037 decision 5).
				{ id: 'saved', href: '/seeker/saved', icon: BookmarkIcon, label: m.shell_nav_saved },
				messages
			]
		},
		{
			id: 'grow',
			label: m.shell_nav_group_grow,
			items: [
				{ id: 'profile', href: '/seeker/profile', icon: UserIcon, label: m.shell_nav_profile },
				{
					id: 'recommendations',
					href: '/seeker/recommendations',
					icon: SparklesIcon,
					label: m.shell_nav_recommendations
				},
				{
					id: 'assessments',
					href: '/seeker/assessments',
					icon: ClipboardCheckIcon,
					label: m.shell_nav_assessments
				},
				{
					id: 'resume',
					href: '/seeker/ai/resume',
					icon: FileSearchIcon,
					label: m.shell_nav_resume_analysis,
					short: m.shell_nav_resume_analysis_short
				},
				{
					id: 'career',
					href: '/seeker/ai/career',
					icon: CompassIcon,
					label: m.shell_nav_career,
					short: m.shell_nav_career_short
				},
				{
					id: 'campus',
					href: '/seeker/campus',
					icon: GraduationCapIcon,
					label: m.shell_nav_campus
				}
			]
		},
		{
			id: 'account',
			label: m.shell_nav_group_account,
			items: [
				{
					id: 'notifications',
					href: '/notifications',
					icon: BellIcon,
					label: m.shell_nav_notifications,
					badge: 'notifications'
				},
				{
					id: 'settings',
					href: '/seeker/settings',
					icon: SettingsIcon,
					label: m.shell_nav_settings
				}
			]
		}
	],
	employer: [
		{
			id: 'main',
			label: m.shell_nav_group_main,
			items: [
				{ id: 'home', href: '/employer', icon: HouseIcon, label: m.shell_nav_dashboard, bar: true },
				{
					id: 'jobs',
					href: '/employer/jobs',
					icon: BriefcaseIcon,
					label: m.shell_nav_my_jobs,
					bar: true
				},
				{
					id: 'applicants',
					href: '/employer/applicants',
					icon: ClipboardListIcon,
					label: m.shell_nav_applicants,
					bar: true
				},
				{
					id: 'talent',
					href: '/employer/talent',
					icon: UserRoundSearchIcon,
					label: m.shell_nav_talent
				},
				messages
			]
		},
		{
			id: 'business',
			label: m.shell_nav_group_business,
			items: [
				{
					id: 'analytics',
					href: '/employer/analytics',
					icon: ChartColumnIcon,
					label: m.shell_nav_analytics
				},
				{
					id: 'billing',
					href: '/employer/billing',
					icon: ReceiptIcon,
					label: m.shell_nav_billing,
					short: m.shell_nav_billing_short
				}
			]
		},
		{
			id: 'organization',
			label: m.shell_nav_group_organization,
			items: [
				{
					id: 'organization',
					href: '/employer/organization',
					icon: BuildingIcon,
					label: m.shell_nav_org_profile,
					short: m.shell_nav_org_profile_short
				}
			]
		}
	],
	campus: [
		{
			id: 'main',
			label: m.shell_nav_group_main,
			items: [
				{ id: 'home', href: '/campus', icon: HouseIcon, label: m.shell_nav_dashboard, bar: true },
				{
					id: 'students',
					href: '/campus/students',
					icon: GraduationCapIcon,
					label: m.shell_nav_students,
					bar: true
				},
				{
					id: 'jobs',
					href: '/campus/jobs',
					icon: BriefcaseIcon,
					label: m.shell_nav_internships,
					short: m.shell_nav_internships_short,
					bar: true
				}
			]
		},
		{
			id: 'organization',
			label: m.shell_nav_group_organization,
			items: [
				{
					id: 'organization',
					href: '/campus/organization',
					icon: BuildingIcon,
					label: m.shell_nav_organization,
					bar: true
				}
			]
		}
	],
	// ADR-0037 decision 5: the business group lists subscriptions, plans and transactions; the
	// billing pages keep their own tabs for the same three pages.
	admin: [
		{
			id: 'overview',
			label: m.shell_nav_group_overview,
			items: [
				{
					id: 'dashboard',
					href: '/admin/dashboard',
					icon: LayoutDashboardIcon,
					label: m.admin_nav_dashboard,
					bar: true
				},
				{
					id: 'analytics',
					href: '/admin/analytics',
					icon: ChartColumnIcon,
					label: m.admin_nav_analytics
				}
			]
		},
		{
			id: 'moderation',
			label: m.shell_nav_group_moderation,
			items: [
				{
					id: 'reports',
					href: '/admin/reports',
					icon: FlagIcon,
					label: m.admin_nav_reports,
					bar: true
				},
				{
					id: 'jobs',
					href: '/admin/jobs',
					icon: BriefcaseIcon,
					label: m.admin_nav_jobs,
					bar: true
				},
				{
					id: 'reviews',
					href: '/admin/reviews',
					icon: StarIcon,
					label: m.admin_nav_reviews,
					short: m.shell_nav_admin_reviews_short
				},
				{
					id: 'organizations',
					href: '/admin/organizations',
					icon: ShieldCheckIcon,
					label: m.admin_nav_organizations
				}
			]
		},
		{
			id: 'users',
			label: m.shell_nav_group_users,
			items: [
				{ id: 'users', href: '/admin/users', icon: UsersIcon, label: m.admin_nav_users, bar: true }
			]
		},
		{
			id: 'content',
			label: m.shell_nav_group_content,
			items: [{ id: 'cms', href: '/admin/cms', icon: NewspaperIcon, label: m.admin_nav_cms }]
		},
		{
			id: 'business',
			label: m.shell_nav_group_business,
			items: [
				{
					id: 'billing',
					href: '/admin/billing',
					icon: CreditCardIcon,
					label: m.admin_billing_nav_subscriptions
				},
				{
					id: 'plans',
					href: '/admin/billing/plans',
					icon: PackageIcon,
					label: m.admin_billing_nav_plans
				},
				{
					id: 'transactions',
					href: '/admin/billing/transactions',
					icon: ArrowLeftRightIcon,
					label: m.admin_billing_nav_transactions
				}
			]
		},
		{
			id: 'system',
			label: m.shell_nav_group_system,
			items: [
				{
					id: 'logs',
					href: '/admin/logs',
					icon: ScrollTextIcon,
					label: m.admin_nav_logs,
					short: m.shell_nav_admin_logs_short
				}
			]
		}
	]
};

const FAB: Record<Role, NavFab | null> = {
	seeker: null,
	employer: {
		href: '/employer/jobs/new',
		icon: PlusIcon,
		label: m.shell_nav_create_job,
		more: [
			{ href: '/employer/talent', icon: UserRoundSearchIcon, label: m.shell_fab_invite_candidate },
			{
				href: '/employer/organization#members',
				icon: UserPlusIcon,
				label: m.shell_fab_invite_teammate,
				managers: true
			}
		]
	},
	campus: { href: '/campus/jobs/new', icon: PlusIcon, label: m.shell_nav_post_internship },
	admin: null
};

/** Every nav href of every role, for the longest-prefix rule of `isCurrent`. */
const ALL_HREFS = [
	...new Set(
		Object.values(NAV).flatMap((groups) => groups.flatMap((g) => g.items.map((i) => i.href)))
	)
];

/** Pages every signed-in role reaches from the top app bar. */
const SHARED = ['/messages', '/notifications', '/account'];

/** The groups of the navigation rail of a role (design §B.2). */
export function navFor(role: Role): NavGroup[] {
	return NAV[role];
}

/** The bottom-bar items of a role, at most four, in rail order. */
export function barItemsFor(role: Role): NavItem[] {
	return NAV[role].flatMap((g) => g.items.filter((i) => i.bar));
}

/** The groups behind "Lainnya": every item that is not on the bottom bar. */
export function moreGroupsFor(role: Role): NavGroup[] {
	return NAV[role]
		.map((g) => ({ ...g, items: g.items.filter((i) => !i.bar) }))
		.filter((g) => g.items.length > 0);
}

/** The FAB of a role, or null when the role has none. */
export function fabFor(role: Role): NavFab | null {
	return FAB[role];
}

/** The pathname without the locale prefix (`/en/employer` → `/employer`). */
function appPath(pathname: string): string {
	return deLocalizeHref(pathname);
}

function within(path: string, href: string): boolean {
	return path === href || path.startsWith(`${href}/`);
}

/**
 * Whether the nav item at `href` is the current one for `pathname`: the pathname is the item or
 * below it, and no longer nav item matches too (so `/employer` is not current on
 * `/employer/jobs`). The campus applicant pages are opened from the campus jobs and have no item
 * of their own, so they count as pages below `/campus/jobs`.
 */
export function isCurrent(pathname: string, href: string): boolean {
	const path = appPath(pathname).replace(/^\/campus\/applicants(?=\/|$)/, '/campus/jobs');
	if (!within(path, href)) return false;
	return !ALL_HREFS.some(
		(other) => other.length > href.length && within(other, href) && within(path, other)
	);
}

/**
 * Whether the authenticated shell (rail, bottom bar, FAB) applies: a signed-in user on a page of
 * their own area, on the shared account pages, or on a page their navigation links to.
 */
export function roleArea(pathname: string, role: Role | null): boolean {
	if (!role) return false;
	const path = appPath(pathname);
	return (
		within(path, `/${role}`) ||
		SHARED.some((href) => within(path, href)) ||
		NAV[role].some((g) => g.items.some((i) => within(path, i.href)))
	);
}

/**
 * Whether some role would get its own frame on `pathname` (its area, the shared account pages
 * or a public page its navigation links to, such as `/jobs` for a seeker). Until the session is
 * known, the shell cannot pick the frame of such a page.
 */
export function claimedByRole(pathname: string): boolean {
	return (Object.keys(NAV) as Role[]).some((role) => roleArea(pathname, role));
}

export type RailPreference = 'expanded' | 'collapsed';

/** localStorage key of the rail collapse toggle (a per-viewer convenience). */
export const RAIL_STORAGE_KEY = 'findme.nav.rail';

const browserStorage = () => localStorage;

/** The stored rail choice, or null when none is stored or storage is unavailable. */
export function loadRailPreference(storage: () => Storage = browserStorage): RailPreference | null {
	try {
		const value = storage().getItem(RAIL_STORAGE_KEY);
		return value === 'expanded' || value === 'collapsed' ? value : null;
	} catch {
		return null;
	}
}

/** Stores the rail choice; a blocked or missing storage keeps it for this page only. */
export function saveRailPreference(
	value: RailPreference,
	storage: () => Storage = browserStorage
): void {
	try {
		storage().setItem(RAIL_STORAGE_KEY, value);
	} catch {
		// Private mode or blocked site data: the choice lasts until reload.
	}
}
