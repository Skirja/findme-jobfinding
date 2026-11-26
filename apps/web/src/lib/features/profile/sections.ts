import { safeNext } from '#lib/features/auth/next.js';
import { m } from '#lib/paraglide/messages.js';
import {
	MISSION_ANCHORS,
	profileMissions,
	type ProfileCompletenessItem
} from './dashboard/missions';

/**
 * The sections of the profile editor in page order (design §B.7, seeker-07). Their ids are the
 * anchors other pages link to (`#skills`, `#badges`, `#resumes`, …), so they never change; the
 * CV section sits right after the basics.
 */
export const PROFILE_SECTIONS = [
	{ id: 'basics', label: () => m.profile_basics_title() },
	{ id: 'resumes', label: () => m.profile_resume_title() },
	{ id: 'experiences', label: () => m.profile_exp_title() },
	{ id: 'educations', label: () => m.profile_edu_title() },
	{ id: 'skills', label: () => m.profile_skills_title() },
	{ id: 'badges', label: () => m.assess_badges_title() },
	{ id: 'portfolios', label: () => m.profile_port_title() },
	{ id: 'video', label: () => m.profile_video_title() }
] as const satisfies readonly { id: string; label: () => string }[];

export type ProfileSectionId = (typeof PROFILE_SECTIONS)[number]['id'];

/**
 * The section the scrollspy marks current: the first one in view, in page order. While none is
 * in view (between two sections) the previous one stays current; before any was seen, the first.
 */
export function activeSection(
	order: readonly string[],
	visible: ReadonlySet<string>,
	previous: string | null
): string | null {
	return order.find((id) => visible.has(id)) ?? previous ?? order[0] ?? null;
}

/**
 * The unlocalized link of an "Unggah CV" call to action (seeker-13): the profile's CV section,
 * carrying the page to return to after the upload. A `next` that is not a same-origin path is
 * dropped. Callers localize it with `localized()`.
 */
export function resumeUploadHref(next?: string | null): string {
	const safe = safeNext(next);
	const query = safe ? `?${new URLSearchParams({ next: safe })}` : '';
	return `/seeker/profile${query}#resumes`;
}

/** The page to return to after a CV upload: `?next` when it is a safe same-origin path. */
export function nextAfterUpload(search: { get(name: string): string | null }): string | null {
	return safeNext(search.get('next'));
}

/** What the section navigation says about a section's share of FR-203 completeness. */
export interface SectionProgress {
	/** Every FR-203 component of the section is completed. */
	done: boolean;
	/** Percentage points the section still adds when completed. */
	gain: number;
}

/**
 * The FR-203 progress per profile section, from the server's `profile_completeness_items` (one
 * rule with the score). Sections without FR-203 components (badges, portfolio, video) have no
 * entry; a breakdown that does not add up to the score gives no entries at all, so the
 * navigation never contradicts the percentage.
 */
export function sectionProgress(
	items: readonly ProfileCompletenessItem[],
	completeness: number
): Map<string, SectionProgress> {
	const progress = new Map<string, SectionProgress>();
	if (!profileMissions(items, completeness).consistent) return progress;
	for (const item of items) {
		const id = MISSION_ANCHORS[item.key];
		const before = progress.get(id) ?? { done: true, gain: 0 };
		progress.set(id, {
			done: before.done && item.completed,
			gain: before.gain + (item.completed ? 0 : item.weight)
		});
	}
	return progress;
}
