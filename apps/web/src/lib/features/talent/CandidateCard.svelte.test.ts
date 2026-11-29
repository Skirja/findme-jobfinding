import { afterEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import type { TalentCandidate } from './types';

// TC-UX-701 (U7 polish, employer-pro-02): sibling candidate cards in the talent grid stretch
// to one height, and their "Lihat profil" / "Undang melamar" rows line up at the bottom.

vi.mock('$app/navigation', () => ({
	afterNavigate: () => {},
	beforeNavigate: () => {},
	onNavigate: () => {},
	disableScrollHandling: () => {},
	goto: vi.fn(async () => {}),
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
	return { page: fixture.fakePage, navigating: fixture.fakeNavigating };
});

const { default: CandidateCard } = await import('./CandidateCard.svelte');

const candidate = (n: number, skills: string[]): TalentCandidate => ({
	user_id: `0192a3b4-0000-7000-8000-00000000010${n}`,
	full_name: `Kandidat ${n}`,
	headline: 'Analis data',
	avatar_url: null,
	location_city: 'Bandung',
	profile_completeness: 80,
	ats_score: 70,
	skills: skills.map((name, i) => ({
		skill_id: `s${n}${i}`,
		name,
		level: 'intermediate',
		verified: false
	}))
});

let grid: HTMLUListElement | null = null;
afterEach(() => grid?.remove());

describe('TC-UX-701 talent candidate cards', () => {
	it('TC-UX-701 sibling cards keep their action rows on one baseline', async () => {
		await page.viewport(1280, 900);
		grid = document.createElement('ul');
		grid.className = 'grid w-[720px] grid-cols-2 gap-4';
		document.body.append(grid);
		const many = ['Analisis data', 'Visualisasi data', 'Statistik terapan', 'Pembelajaran mesin'];
		render(CandidateCard, {
			target: grid,
			props: { candidate: candidate(1, many), oninvite: vi.fn() }
		});
		render(CandidateCard, {
			target: grid,
			props: { candidate: candidate(2, ['Go']), oninvite: vi.fn() }
		});
		const invites = page.getByTestId('talent-invite');
		await expect.element(invites.nth(1)).toBeVisible();
		const [a, b] = invites.elements().map((el) => el.getBoundingClientRect().bottom);
		expect(Math.abs(a - b)).toBeLessThan(1);
	});
});
