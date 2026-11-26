import { describe, expect, it } from 'vitest';
import type { AdminContentSummary, ContentForm } from '#lib/features/admin/types.js';
import {
	editKey,
	PARENT_SEARCH_PER_PAGE,
	parentResults,
	parentSearchQuery,
	saveActions,
	saveOutcome
} from './editor';

// TC-UX-605 (U6, H-10, campus-admin-12, design doc §C U6): the CMS editor changes status in one
// way only, through its save buttons, so a status change always saves the input on screen. A
// new item or a draft gets the split button "Simpan draf | Simpan & terbitkan"; the other
// statuses are reached from the menu beside it. The parent is picked by title, never typed as
// an ID, and an item is never offered as its own parent.

const form = (over: Partial<ContentForm> = {}): ContentForm => ({
	slug: 'tentang',
	title: 'Tentang kami',
	body: '# Halo',
	type: 'page',
	status: 'draft',
	parent_id: '',
	seo_title: '',
	seo_description: '',
	og_image: '',
	category: '',
	...over
});

const summary = (id: string, title: string): AdminContentSummary => ({
	id,
	slug: title.toLowerCase().replace(/\s+/g, '-'),
	title,
	type: 'page',
	status: 'published',
	parent_id: null,
	metadata: {},
	author_id: '0192a3b4-0000-7000-8000-00000000aaaa',
	published_at: null,
	created_at: '2026-11-01T00:00:00Z',
	updated_at: '2026-11-01T00:00:00Z'
});

describe('TC-UX-605 status changes only through the save buttons', () => {
	it('TC-UX-605 a new item saves as a draft or saves and publishes, nothing else', () => {
		expect(saveActions(null)).toEqual({ primary: ['draft', 'published'], more: [] });
	});

	it('TC-UX-605 a draft gets the split button and can be archived from the menu', () => {
		expect(saveActions('draft')).toEqual({ primary: ['draft', 'published'], more: ['archived'] });
	});

	it('TC-UX-605 an archived item keeps its status on save, publishes, or goes back to draft', () => {
		expect(saveActions('archived')).toEqual({
			primary: ['archived', 'published'],
			more: ['draft']
		});
	});

	it('TC-UX-605 a published item only saves; draft and archive are in the menu', () => {
		expect(saveActions('published')).toEqual({
			primary: ['published'],
			more: ['draft', 'archived']
		});
	});

	it('TC-UX-605 the toast names what the save did', () => {
		expect(saveOutcome(null, 'draft')).toBe('created');
		expect(saveOutcome(null, 'published')).toBe('published');
		expect(saveOutcome('draft', 'published')).toBe('published');
		expect(saveOutcome('archived', 'published')).toBe('published');
		expect(saveOutcome('published', 'published')).toBe('saved');
		expect(saveOutcome('draft', 'draft')).toBe('saved');
		expect(saveOutcome('published', 'archived')).toBe('archived');
		expect(saveOutcome('published', 'draft')).toBe('unpublished');
		expect(saveOutcome('archived', 'draft')).toBe('unpublished');
	});
});

describe('TC-UX-605 unsaved input', () => {
	it('TC-UX-605 every editable field counts as a change', () => {
		const base = editKey(form());
		for (const over of [
			{ slug: 'tentang-kami' },
			{ title: 'Tentang' },
			{ body: '# Halo!' },
			{ type: 'faq' as const },
			{ parent_id: '0192a3b4-0000-7000-8000-000000000001' },
			{ seo_title: 'SEO' },
			{ seo_description: 'Deskripsi' },
			{ og_image: 'https://cdn.example.com/a.png' },
			{ category: 'interview' as const }
		]) {
			expect(editKey(form(over))).not.toBe(base);
		}
	});

	it('TC-UX-605 the status is not input: it changes only by saving', () => {
		expect(editKey(form({ status: 'published' }))).toBe(editKey(form()));
	});

	it('TC-UX-605 the key does not depend on the order of the fields', () => {
		const f = form();
		const reordered = Object.fromEntries(Object.entries(f).reverse()) as unknown as ContentForm;
		expect(editKey(reordered)).toBe(editKey(f));
	});
});

describe('TC-UX-605 parent picked by title', () => {
	it('TC-UX-605 a blank search asks nothing; a search is trimmed and capped at 100', () => {
		expect(parentSearchQuery('')).toBeNull();
		expect(parentSearchQuery('   ')).toBeNull();
		expect(parentSearchQuery('  karier ')).toEqual({
			q: 'karier',
			page: 1,
			per_page: PARENT_SEARCH_PER_PAGE
		});
		expect(parentSearchQuery('a'.repeat(150))?.q).toHaveLength(100);
	});

	it('TC-UX-605 the item itself is never offered as its own parent', () => {
		const self = '0192a3b4-0000-7000-8000-000000000001';
		const other = '0192a3b4-0000-7000-8000-000000000002';
		const items = [summary(self, 'Tentang kami'), summary(other, 'Karier')];
		expect(parentResults(items, self).map((i) => i.id)).toEqual([other]);
		expect(parentResults(items, null).map((i) => i.id)).toEqual([self, other]);
	});
});
