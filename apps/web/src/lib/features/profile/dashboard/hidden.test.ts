import { describe, expect, it } from 'vitest';
import { DASHBOARD_CARDS, HIDDEN_CARDS_KEY, createHiddenCards } from './hidden.svelte';

// UI-27 (ADR-0038 rule 5): every gamification card can be hidden and shown again. The choice is
// a per-browser convenience in localStorage, not business data: a storage that is missing,
// full, blocked or holding garbage never breaks the dashboard, it only forgets the choice.

function memoryStorage(initial: Record<string, string> = {}) {
	const data = new Map(Object.entries(initial));
	return {
		getItem: (k: string) => data.get(k) ?? null,
		setItem: (k: string, v: string) => void data.set(k, v),
		data
	};
}

const throwing = {
	getItem: () => {
		throw new DOMException('blocked', 'SecurityError');
	},
	setItem: () => {
		throw new DOMException('full', 'QuotaExceededError');
	}
};

describe('UI-27 hidden dashboard cards', () => {
	it('UI-27 hides and shows a card and remembers it', () => {
		const storage = memoryStorage();
		const cards = createHiddenCards(() => storage);
		expect(cards.isHidden('missions')).toBe(false);
		cards.hide('missions');
		expect(cards.isHidden('missions')).toBe(true);
		expect(JSON.parse(storage.data.get(HIDDEN_CARDS_KEY) ?? '[]')).toEqual(['missions']);
		expect(createHiddenCards(() => storage).isHidden('missions')).toBe(true);
		cards.showAll();
		expect(cards.hidden).toEqual([]);
		expect(createHiddenCards(() => storage).isHidden('missions')).toBe(false);
	});

	it('UI-27 every gamification card is dismissible', () => {
		expect([...DASHBOARD_CARDS].sort()).toEqual(
			['badges', 'missions', 'momentum', 'progress'].sort()
		);
	});

	it('UI-27 ignores unknown ids and unreadable values', () => {
		const storage = memoryStorage({ [HIDDEN_CARDS_KEY]: '["momentum","nope",3]' });
		expect(createHiddenCards(() => storage).hidden).toEqual(['momentum']);
		const garbage = memoryStorage({ [HIDDEN_CARDS_KEY]: '{not json' });
		expect(createHiddenCards(() => garbage).hidden).toEqual([]);
	});

	it('UI-27 works without storage, in memory only', () => {
		const blocked = createHiddenCards(() => throwing);
		blocked.hide('badges');
		expect(blocked.isHidden('badges')).toBe(true);
		const none = createHiddenCards(() => null);
		none.hide('progress');
		expect(none.isHidden('progress')).toBe(true);
	});
});
