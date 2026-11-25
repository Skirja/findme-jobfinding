/** The gamification cards of the seeker dashboard; each can be hidden (UI-27, ADR-0038 rule 5). */
export const DASHBOARD_CARDS = ['progress', 'missions', 'momentum', 'badges'] as const;
export type DashboardCard = (typeof DASHBOARD_CARDS)[number];

/** localStorage key of the hidden cards: a per-browser convenience, never business data. */
export const HIDDEN_CARDS_KEY = 'findme.seeker.dashboard.hidden';

type KeyValueStorage = Pick<Storage, 'getItem' | 'setItem'>;

function isCard(value: unknown): value is DashboardCard {
	return DASHBOARD_CARDS.includes(value as DashboardCard);
}

function read(storage: () => KeyValueStorage | null): DashboardCard[] {
	try {
		const raw = storage()?.getItem(HIDDEN_CARDS_KEY);
		const parsed: unknown = raw ? JSON.parse(raw) : [];
		return Array.isArray(parsed) ? [...new Set(parsed.filter(isCard))] : [];
	} catch {
		return [];
	}
}

/**
 * The cards the viewer hid. Reading and writing storage may fail (private mode, blocked site
 * data, quota); the choice then lives in memory for this page only.
 */
export function createHiddenCards(storage: () => KeyValueStorage | null) {
	let hidden = $state<DashboardCard[]>(read(storage));

	function save() {
		try {
			storage()?.setItem(HIDDEN_CARDS_KEY, JSON.stringify(hidden));
		} catch {
			// Not persisted: the cards stay hidden until the page is left.
		}
	}

	return {
		get hidden(): readonly DashboardCard[] {
			return hidden;
		},
		isHidden(card: DashboardCard): boolean {
			return hidden.includes(card);
		},
		hide(card: DashboardCard) {
			if (hidden.includes(card)) return;
			hidden = [...hidden, card];
			save();
		},
		showAll() {
			hidden = [];
			save();
		}
	};
}

export type HiddenCards = ReturnType<typeof createHiddenCards>;

/** The browser's localStorage, or null where reading it throws. */
export function browserStorage(): KeyValueStorage | null {
	try {
		return globalThis.localStorage ?? null;
	} catch {
		return null;
	}
}
