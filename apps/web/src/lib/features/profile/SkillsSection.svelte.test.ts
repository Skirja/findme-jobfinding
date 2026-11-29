import { afterEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import type { UserSkill } from './types';

// TC-UX-701 (U7, 320-390 px; audit re-run seeker-02): every skill row keeps one layout on a
// phone. The level select and the remove button stay on the row's line at the right edge, so a
// long name or the verified badge never pushes the remove button onto a line of its own.

vi.mock('$app/navigation', () => ({
	afterNavigate: () => {},
	beforeNavigate: () => {},
	onNavigate: () => {},
	goto: vi.fn(async () => {})
}));
vi.mock('$app/state', async () => {
	const fixture = await import('#lib/components/shell/app-shell.testing.svelte.js');
	return { page: fixture.fakePage, navigating: fixture.fakeNavigating };
});
vi.mock('svelte-sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));

const data = vi.hoisted(() => ({ skills: [] as unknown[] }));

vi.mock('./queries', () => {
	const query = (get: () => unknown) => ({
		get data() {
			return get();
		},
		isPending: false,
		isError: false,
		error: null,
		refetch: async () => {}
	});
	const idle = () => ({ isPending: false, mutateAsync: vi.fn(async () => ({})) });
	return {
		createUserSkillsQuery: () => query(() => data.skills),
		createAddSkill: idle,
		createUpdateSkill: idle,
		createDeleteSkill: idle,
		createSkillSearch: () => query(() => [])
	};
});

const { default: SkillsSection } = await import('./SkillsSection.svelte');
const { default: TooltipHost } = await import('./TooltipHost.testing.svelte');

function skill(id: string, name: string, verified: boolean): UserSkill {
	return {
		id,
		skill_id: `k-${id}`,
		name,
		category: 'technical',
		level: verified ? 'beginner' : 'advanced',
		verified,
		verified_at: verified ? '2026-11-01T08:00:00Z' : null
	} as UserSkill;
}

afterEach(() => {
	document.body.innerHTML = '';
});

describe('TC-UX-701 skill rows on a phone', () => {
	it('TC-UX-701 the select and the remove button share the row line and line up across rows', async () => {
		await page.viewport(390, 844);
		data.skills = [
			skill('s1', 'Communication', false),
			skill('s2', 'Go', true),
			skill('s3', 'JavaScript', false),
			skill('s4', 'Svelte', false)
		];
		// The card's content width on a 390 px phone.
		const host = document.createElement('div');
		host.style.width = '324px';
		document.body.append(host);
		render(TooltipHost, { target: host, props: { component: SkillsSection } });

		const rows = [...host.querySelectorAll('li[data-skill-id]')];
		expect(rows).toHaveLength(4);
		const lefts = new Set<number>();
		const rights = new Set<number>();
		for (const row of rows) {
			const select = row.querySelector('select')!.getBoundingClientRect();
			const remove = row.querySelector('button')!.getBoundingClientRect();
			const mid = (r: DOMRect) => Math.round(r.top + r.height / 2);
			expect(Math.abs(mid(remove) - mid(select)), row.textContent ?? '').toBeLessThanOrEqual(1);
			expect(remove.left).toBeGreaterThan(select.right);
			lefts.add(Math.round(select.left));
			rights.add(Math.round(remove.right));
		}
		expect([...lefts]).toHaveLength(1);
		expect([...rights]).toHaveLength(1);
	});
});
