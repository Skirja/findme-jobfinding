import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { SvelteURL } from 'svelte/reactivity';
import type { HistoryPage, ResumeAnalysis } from './types';

// AI resume analyzer (U4, audit seeker-14, seeker-08, seeker-13): while an analysis runs the page
// shows the staged progress panel, and the history stays usable: opening an earlier analysis
// shows it under the panel. The shown analysis and the history page live in the URL (urlState),
// and "Unggah CV" leads to the resume section of the profile with the way back in `next`.

const kit = vi.hoisted(() => ({ goto: vi.fn<(url: string, opts?: unknown) => Promise<void>>() }));

vi.mock('$app/navigation', () => ({
	afterNavigate: () => {},
	beforeNavigate: () => {},
	onNavigate: () => {},
	disableScrollHandling: () => {},
	goto: kit.goto,
	invalidate: vi.fn(async () => {}),
	invalidateAll: vi.fn(async () => {}),
	refreshAll: vi.fn(async () => {}),
	preloadCode: vi.fn(async () => {}),
	preloadData: vi.fn(async () => {}),
	pushState: vi.fn(),
	replaceState: vi.fn(),
	snapshot: {}
}));
vi.mock('$app/state', async () => {
	const fixture = await import('#lib/components/shell/app-shell.testing.svelte.js');
	return {
		page: fixture.fakePage,
		navigating: fixture.fakeNavigating,
		updated: { current: false, check: async () => false }
	};
});
// Like SvelteKit's applyAction: a submit's result becomes `page.form` (Superforms reads it back).
vi.mock('$app/forms', async (importOriginal) => ({
	...(await importOriginal<object>()),
	applyAction: async (result: { type: string; status?: number; data?: unknown }) => {
		const { fakePage } = await import('#lib/components/shell/app-shell.testing.svelte.js');
		if (result.type !== 'success' && result.type !== 'failure') return;
		Object.assign(fakePage, {
			form: Object.freeze(result.data ?? null),
			status: result.status ?? 200
		});
	}
}));
vi.mock('svelte-sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));

function analysisOf(id: string, file: string): ResumeAnalysis {
	return {
		id,
		resume_id: 'r1',
		resume_file_name: file,
		ats_score: 72,
		score_breakdown: { keywords: 30, sections: 20, format: 12, length: 10 },
		suggestions: [],
		keywords_found: ['Svelte'],
		keywords_missing: [],
		format_issues: [],
		language: 'id',
		analyzed_at: '2026-11-20T08:00:00Z'
	};
}

const OLD = '0192a3b4-0000-7000-8000-0000000000a1';
const NEW = '0192a3b4-0000-7000-8000-0000000000a2';

const api = vi.hoisted(() => ({
	analyses: {} as Record<string, unknown>,
	history: null as unknown,
	resumes: [] as unknown[],
	analyze: {
		mutateAsync: vi.fn<(resumeId: string) => Promise<unknown>>()
	}
}));

vi.mock('./queries', () => ({
	createAnalysesQuery: () => ({
		isPending: false,
		isError: false,
		error: null,
		get data() {
			return api.history;
		},
		refetch: async () => {}
	}),
	createAnalysisQuery: (id: () => string | null) => ({
		get isPending() {
			return false;
		},
		get isError() {
			return false;
		},
		error: null,
		get data() {
			const v = id();
			return v === null ? undefined : api.analyses[v];
		},
		refetch: async () => {}
	}),
	createAnalyzeResume: () => api.analyze
}));
vi.mock('#lib/features/profile/queries.js', () => ({
	createResumesQuery: () => ({
		isPending: false,
		isError: false,
		error: null,
		get data() {
			return api.resumes;
		},
		refetch: async () => {}
	})
}));

const { fakePage, visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { default: ResumeAnalyzerPage } = await import('./ResumeAnalyzerPage.svelte');
const { m } = await import('#lib/paraglide/messages.js');

function deferred<T>() {
	let resolve!: (v: T) => void;
	const promise = new Promise<T>((res) => (resolve = res));
	return { promise, resolve };
}

beforeEach(() => {
	visit('/seeker/ai/resume', '/seeker/ai/resume');
	api.analyses = { [OLD]: analysisOf(OLD, 'cv-lama.pdf') };
	const page: HistoryPage<ResumeAnalysis> = {
		items: [analysisOf(OLD, 'cv-lama.pdf')],
		meta: { page: 1, per_page: 10, total: 1, total_pages: 1 }
	};
	api.history = page;
	api.resumes = [
		{ id: '0192a3b4-0000-7000-8000-0000000000b1', file_name: 'cv-baru.pdf', is_primary: true }
	];
	api.analyze.mutateAsync.mockReset();
	kit.goto.mockReset();
	kit.goto.mockImplementation(async (url: string) => {
		fakePage.url = new SvelteURL(url, 'http://localhost');
	});
});

describe('ResumeAnalyzerPage', () => {
	it('shows the staged progress panel while the analysis runs, and the history stays open', async () => {
		const run = deferred<ResumeAnalysis>();
		api.analyze.mutateAsync.mockReturnValue(run.promise);
		const screen = await render(ResumeAnalyzerPage);
		await screen.getByTestId('analyze-submit').click();

		const panel = screen.getByTestId('ai-progress');
		await expect.element(panel).toBeVisible();
		await expect.element(panel.getByRole('progressbar')).toBeVisible();
		await expect
			.element(screen.getByTestId('ai-progress-stage'))
			.toHaveTextContent(m.ai_progress_resume_read());

		const item = screen.getByTestId('analysis-history-item');
		await expect.element(item).toBeEnabled();
		await item.click();
		await expect.poll(() => fakePage.url.searchParams.get('analysis')).toBe(OLD);
		await expect.element(screen.getByTestId('analysis-file')).toHaveTextContent('cv-lama.pdf');
		await expect.element(panel).toBeVisible();

		api.analyses[NEW] = analysisOf(NEW, 'cv-baru.pdf');
		run.resolve(analysisOf(NEW, 'cv-baru.pdf'));
		await expect.poll(() => fakePage.url.searchParams.get('analysis')).toBe(NEW);
	});

	it('keeps the history page in the URL', async () => {
		api.history = {
			items: [analysisOf(OLD, 'cv-lama.pdf')],
			meta: { page: 1, per_page: 10, total: 25, total_pages: 3 }
		};
		const screen = await render(ResumeAnalyzerPage);
		const pager = screen.getByRole('navigation', { name: m.ai_history_pager() });
		await pager.getByRole('link', { name: m.common_pager_next() }).click();
		await expect.poll(() => fakePage.url.searchParams.get('page')).toBe('2');
	});
});

describe('ResumeAnalyzerPage without a resume', () => {
	it('"Unggah CV" opens the resume section of the profile and comes back here', async () => {
		api.resumes = [];
		const screen = await render(ResumeAnalyzerPage);
		const link = screen.getByRole('link', { name: m.ai_resume_upload() });
		const href = new URL(link.element().getAttribute('href') ?? '', 'http://localhost');
		expect(href.pathname).toBe('/seeker/profile');
		expect(href.searchParams.get('next')).toBe('/seeker/ai/resume');
		expect(href.hash).toBe('#resumes');
	});

	it('"Unggah CV" in English comes back to the English page (TC-UX-408, seeker-13)', async () => {
		api.resumes = [];
		visit('/en/seeker/ai/resume', '/seeker/ai/resume');
		const screen = await render(ResumeAnalyzerPage);
		const link = screen.getByRole('link', { name: m.ai_resume_upload() });
		const href = new URL(link.element().getAttribute('href') ?? '', 'http://localhost');
		expect(href.searchParams.get('next')).toBe('/en/seeker/ai/resume');
		expect(href.hash).toBe('#resumes');
	});

	it('TC-UX-702 shows one empty state, "Belum ada CV", and no "Belum ada analisis" (seeker-10)', async () => {
		api.resumes = [];
		api.history = { items: [], meta: { page: 1, per_page: 10, total: 0, total_pages: 0 } };
		const screen = await render(ResumeAnalyzerPage);
		await expect.element(screen.getByText(m.ai_resume_no_resumes_title())).toBeVisible();
		expect(screen.container.textContent).not.toContain(m.ai_result_empty_title());
		expect(screen.container.textContent).not.toContain(m.ai_result_empty_body());
	});
});
