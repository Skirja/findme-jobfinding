import type { AdminContentSummary, ContentForm, ContentStatus } from '#lib/features/admin/types.js';
import type { ParentSearch } from './queries';

/**
 * The status a save gives the item. The editor has no status field: the status changes only
 * through these save actions, so a status change always saves the input on screen
 * (campus-admin-12, H-10).
 */
export interface SaveActions {
	/** The buttons of the split button, in order; the last one is the main action. */
	primary: ContentStatus[];
	/** The other statuses, offered in the menu beside the split button. */
	more: ContentStatus[];
}

/**
 * A new item or a draft: "Simpan draf | Simpan & terbitkan". An archived item: "Simpan |
 * Simpan & terbitkan". A published item: "Simpan". A new item has no menu; a saved one can
 * move to the statuses it is not in.
 */
export function saveActions(current: ContentStatus | null): SaveActions {
	switch (current) {
		case null:
			return { primary: ['draft', 'published'], more: [] };
		case 'draft':
			return { primary: ['draft', 'published'], more: ['archived'] };
		case 'archived':
			return { primary: ['archived', 'published'], more: ['draft'] };
		case 'published':
			return { primary: ['published'], more: ['draft', 'archived'] };
	}
}

/** What a save did, for its toast. */
export type SaveOutcome = 'created' | 'published' | 'archived' | 'unpublished' | 'saved';

export function saveOutcome(before: ContentStatus | null, after: ContentStatus): SaveOutcome {
	if (after !== before) {
		if (after === 'published') return 'published';
		if (before === null) return 'created';
		return after === 'archived' ? 'archived' : 'unpublished';
	}
	return 'saved';
}

/** The fields an admin edits, in a fixed order; the status is set by the save action. */
const EDITED: (keyof ContentForm)[] = [
	'slug',
	'title',
	'body',
	'type',
	'parent_id',
	'seo_title',
	'seo_description',
	'og_image',
	'category'
];

/**
 * The input as one comparable value: unsaved input is a difference from the key taken at the
 * last save (Superforms clears its tainted state after every submit, a failed one included).
 */
export function editKey(f: ContentForm): string {
	return JSON.stringify(EDITED.map((k) => f[k]));
}

/** Results asked for by the parent picker. */
export const PARENT_SEARCH_PER_PAGE = 8;
/** `q` of `GET /admin/content`: 1..100 characters. */
const PARENT_Q_MAX = 100;

/** The title search of the parent picker; null (no request) while the text is blank. */
export function parentSearchQuery(text: string): ParentSearch | null {
	const q = [...text.trim()].slice(0, PARENT_Q_MAX).join('').trim();
	if (q === '') return null;
	return { q, page: 1, per_page: PARENT_SEARCH_PER_PAGE };
}

/** The search results offered as parent: never the item itself. */
export function parentResults(
	items: AdminContentSummary[],
	selfId: string | null
): AdminContentSummary[] {
	return items.filter((c) => c.id !== selfId);
}
