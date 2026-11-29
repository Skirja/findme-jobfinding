import { describe, expect, it } from 'vitest';
import { STATUS_TONES } from '#lib/design/status-tone.js';
import * as adminLabels from './labels';
import * as campusLabels from '#lib/features/campus/labels.js';
import * as reviewLabels from '#lib/features/reviews/labels.js';

// U7 sweep of the employer, campus and admin areas (design doc §C U7; audit design-system-12,
// -13, -14, campus-admin-10, -17, -24, T10). The rules are about how the pages are put
// together, so they are read from the sources: one pager, one heading, shaped skeletons and
// status badges from the shared tone map.

const sources = import.meta.glob<string>(
	[
		'/src/lib/features/{admin,campus,cms,reviews,billing,applications,assessments}/**/*.svelte',
		'!**/*.testing.svelte'
	],
	{ query: '?raw', import: 'default', eager: true }
);

const name = (path: string) => path.replace('/src/lib/features/', '');
const pick = (re: RegExp) => Object.entries(sources).filter(([p]) => re.test(name(p)));

/** The admin work pages: every `*Page.svelte` of the admin area and the review queue. */
const adminPages = pick(/^(admin\/\w+Page|reviews\/AdminReviewsPage)\.svelte$/);

describe('T10 one pager for the admin tables', () => {
	it('T10 AdminPager is gone and no page imports it', () => {
		expect(adminPages.length).toBeGreaterThan(10);
		expect(Object.keys(sources).filter((p) => p.endsWith('/AdminPager.svelte'))).toEqual([]);
		const users = Object.entries(sources)
			.filter(([, src]) => /AdminPager/.test(src))
			.map(([p]) => name(p));
		expect(users).toEqual([]);
	});

	it('T10 every paged admin list uses the shared Pager with a focus target', () => {
		const paged = adminPages.filter(([, src]) => /<Pager\b/.test(src));
		expect(paged.map(([p]) => name(p))).toEqual(
			expect.arrayContaining([
				'admin/UsersPage.svelte',
				'admin/OrganizationsPage.svelte',
				'admin/SubscriptionsPage.svelte',
				'admin/TransactionsPage.svelte',
				'admin/ContentListPage.svelte',
				'reviews/AdminReviewsPage.svelte'
			])
		);
		for (const [p, src] of paged) {
			const pager = src.match(/<Pager\b[^>]*>/s)?.[0] ?? '';
			expect(pager, name(p)).toMatch(/focusTarget="#[\w-]+"/);
			const id = pager.match(/focusTarget="#([\w-]+)"/)?.[1];
			expect(src, `${name(p)} has the element #${id}`).toContain(`id="${id}"`);
		}
	});
});

describe('design-system-14 one heading scale for the admin pages', () => {
	it('design-system-14 every admin page takes its only h1 from PageHeader', () => {
		const raw = adminPages.filter(([, src]) => /<h1\b/.test(src)).map(([p]) => name(p));
		expect(raw).toEqual([]);
		const without = adminPages
			.filter(([, src]) => !/<PageHeader\b/.test(src))
			.map(([p]) => name(p));
		expect(without).toEqual([]);
	});

	it('design-system-14 a plan card title is not larger than the section heading above it', () => {
		const [, cards] = pick(/^billing\/PlanCards\.svelte$/)[0];
		const h3 = cards.match(/<h3\b[^>]*>/)?.[0] ?? '';
		expect(h3).toContain('text-title-md');
		expect(h3).not.toMatch(/text-(xl|2xl|3xl)/);
	});
});

describe('design-system-13 skeletons shaped like the content', () => {
	it('design-system-13 every loading state of the admin, billing, pipeline and assessment pages names its shape', () => {
		const pages = pick(
			/^(admin\/\w+Page|reviews\/AdminReviewsPage|billing\/BillingPage|applications\/(AnalyticsPage|ApplicantProfilePage)|assessments\/AssessmentsPage)\.svelte$/
		);
		expect(pages.length).toBeGreaterThan(15);
		const generic = pages.flatMap(([p, src]) =>
			[...src.matchAll(/<Loading\b[^>]*>/g)]
				.filter((x) => !/\bvariant=/.test(x[0]))
				.map((x) => `${name(p)}: ${x[0]}`)
		);
		expect(generic).toEqual([]);
	});
});

describe('campus-admin-17 status badges from the shared tone map', () => {
	it('campus-admin-17 the label modules keep no variant map of their own', () => {
		const own = [adminLabels, campusLabels, reviewLabels].flatMap((mod) =>
			Object.keys(mod).filter((k) => /Variant$/.test(k))
		);
		expect(own).toEqual([]);
	});

	it('campus-admin-17 every Badge of the admin, campus, CMS and review pages is a status tone', () => {
		const files = pick(/^(admin|campus|cms|reviews)\//);
		const tones: readonly string[] = STATUS_TONES;
		const wrong = files.flatMap(([p, src]) =>
			[...src.matchAll(/<Badge\b[^>]*?\bvariant=(\{[^}]*\}|"[^"]*")/gs)]
				.map((x) => x[1])
				.filter((v) => {
					if (/^\{statusTone\(/.test(v)) return false;
					const literals = [...v.matchAll(/'([a-z-]+)'|"([a-z-]+)"/g)].map((l) => l[1] ?? l[2]);
					return literals.length === 0 || literals.some((l) => !tones.includes(l));
				})
				.map((v) => `${name(p)}: ${v}`)
		);
		expect(wrong).toEqual([]);
	});
});

describe('campus-admin-24 dialogs cancel with the admin key', () => {
	it('campus-admin-24 the plan delete dialog does not borrow the report cancel label', () => {
		const [, plans] = pick(/^admin\/PlansPage\.svelte$/)[0];
		expect(plans).not.toContain('m.report_cancel()');
		expect(plans).toContain('m.admin_cancel()');
	});

	it('campus-admin-24 every admin dialog with a submit button also offers Batal', () => {
		const dialogs = pick(/^(admin|reviews)\/\w+\.svelte$/).filter(
			([, src]) => /<(Alert)?Dialog\.Content\b/.test(src) && /<Form\.Button\b/.test(src)
		);
		expect(dialogs.map(([p]) => name(p))).toContain('admin/PlanFormDialog.svelte');
		const missing = dialogs
			.filter(([, src]) => !src.includes('m.admin_cancel()'))
			.map(([p]) => name(p));
		expect(missing).toEqual([]);
	});
});

describe('U7 empty states of the employer, campus and admin pages carry an illustration', () => {
	const extra = import.meta.glob<string>(
		[
			'/src/lib/features/talent/{CandidateProfilePage,TalentSearchPage}.svelte',
			'/src/lib/features/jobs-manage/{JobEditPage,MyJobsPage}.svelte'
		],
		{ query: '?raw', import: 'default', eager: true }
	);
	const pages = [
		...pick(
			/^(admin\/\w+Page|reviews\/AdminReviewsPage|cms\/ContentEditorPage|campus\/(AffiliationPage|CampusStudentsPage|CampusDashboardPage)|applications\/(ApplicantsPage|AnalyticsPage)|billing\/InvoiceView)\.svelte$/
		),
		...Object.entries(extra)
	];

	it('U7 every page-level Empty renders an illustration (a section-level one, h3, keeps the icon)', () => {
		expect(pages.length).toBeGreaterThan(20);
		const bare = pages.flatMap(([p, src]) =>
			[...src.matchAll(/<Empty\b/g)].flatMap((x) => {
				const rest = src.slice(x.index);
				const selfClosing = /^<Empty\b(?:[^>]|=>)*?\/>/s.exec(rest);
				const close = rest.indexOf('</Empty>');
				const block = selfClosing ? selfClosing[0] : rest.slice(0, close);
				const opening = /^<Empty\b(?:[^>]|=>)*?>/s.exec(rest)?.[0] ?? '';
				if (/headingLevel=\{3\}/.test(opening)) return [];
				return block.includes('{#snippet illustration()}')
					? []
					: [`${name(p)}: ${opening.replace(/\s+/g, ' ').slice(0, 90)}`];
			})
		);
		expect(bare).toEqual([]);
	});
});
