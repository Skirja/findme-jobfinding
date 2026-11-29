import { describe, expect, it } from 'vitest';

// TC-UX-701 (U7 polish, employer-14, campus-03/-07/-08): the employer and campus work pages
// share one content column, the shell's `main`. A page fills it and never centres itself in a
// narrower box of its own, so the page title keeps one left edge when the rail switches pages.
// A form inside a page may keep a readable max width, aligned to that same left edge.

const pages = import.meta.glob<string>(
	[
		'/src/lib/features/billing/{BillingPage,InvoiceView}.svelte',
		'/src/lib/features/jobs-manage/{MyJobsPage,JobEditPage}.svelte',
		'/src/lib/features/jobs-manage/dashboard/EmployerDashboard.svelte',
		'/src/lib/features/organization/OrganizationPage.svelte',
		'/src/lib/features/applications/{ApplicantsPage,ApplicantProfilePage,AnalyticsPage}.svelte',
		'/src/lib/features/talent/{TalentSearchPage,CandidateProfilePage}.svelte'
	],
	{ query: '?raw', import: 'default', eager: true }
);

const forms = import.meta.glob<string>(
	'/src/lib/features/organization/{OrganizationForm,CultureForm,AcademicForm}.svelte',
	{ query: '?raw', import: 'default', eager: true }
);

const name = (path: string) => path.replace('/src/lib/features/', '');

/** The markup after the script, style and head blocks. */
const markup = (src: string) =>
	src
		.replace(/<script\b[\s\S]*?<\/script>/g, '')
		.replace(/<style\b[\s\S]*?<\/style>/g, '')
		.replace(/<svelte:head>[\s\S]*?<\/svelte:head>/g, '');

describe('TC-UX-701 one content column for the employer and campus pages', () => {
	it('TC-UX-701 no work page narrows or centres its root column', () => {
		expect(Object.keys(pages)).toHaveLength(11);
		const narrowed = Object.entries(pages)
			.filter(([, src]) => {
				const root = /<[a-zA-Z][^>]*?class="([^"]*)"/.exec(markup(src).trimStart())?.[1] ?? '';
				return /\b(mx-auto|max-w-\S+)/.test(root);
			})
			.map(([p]) => name(p));
		expect(narrowed).toEqual([]);
	});

	it('TC-UX-701 nothing inside a work page is centred away from the column edge', () => {
		const centred = Object.entries(pages)
			.filter(([, src]) => /\bmx-auto\b/.test(markup(src)))
			.map(([p]) => name(p));
		expect(centred).toEqual([]);
	});

	it('TC-UX-701 the organization profile forms keep a readable width at the column edge', () => {
		expect(Object.keys(forms)).toHaveLength(3);
		const wide = Object.entries(forms)
			.filter(([, src]) => {
				const form = /<form\b[^>]*?class="([^"]*)"/.exec(src)?.[1] ?? '';
				return !/\bmax-w-2xl\b/.test(form) || /\bmx-auto\b/.test(form);
			})
			.map(([p]) => name(p));
		expect(wide).toEqual([]);
	});
});
