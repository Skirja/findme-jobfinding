/**
 * localStorage key of the organizations whose "Mulai di FINDME" checklist was hidden in this
 * browser: a per-browser convenience, never business data. Hiding it for one organization keeps
 * it visible after joining another.
 */
export const ONBOARDING_DISMISSED_KEY = 'findme.employer.onboarding.dismissed';

type KeyValueStorage = Pick<Storage, 'getItem' | 'setItem'>;

function read(storage: () => KeyValueStorage | null): string[] {
	try {
		const raw = storage()?.getItem(ONBOARDING_DISMISSED_KEY);
		const parsed: unknown = raw ? JSON.parse(raw) : [];
		return Array.isArray(parsed) ? parsed.filter((v): v is string => typeof v === 'string') : [];
	} catch {
		return [];
	}
}

/**
 * Whether the checklist is hidden for an organization. Reading and writing storage may fail
 * (private mode, blocked site data); the choice then lives in memory for this page only.
 */
export function createOnboardingDismissal(storage: () => KeyValueStorage | null) {
	let dismissed = $state<string[]>(read(storage));

	function save() {
		try {
			storage()?.setItem(ONBOARDING_DISMISSED_KEY, JSON.stringify(dismissed));
		} catch {
			// Not persisted: the checklist stays hidden until the page is left.
		}
	}

	return {
		isDismissed(organizationId: string): boolean {
			return dismissed.includes(organizationId);
		},
		dismiss(organizationId: string) {
			if (dismissed.includes(organizationId)) return;
			dismissed = [...dismissed, organizationId];
			save();
		},
		restore(organizationId: string) {
			dismissed = dismissed.filter((id) => id !== organizationId);
			save();
		}
	};
}

export type OnboardingDismissal = ReturnType<typeof createOnboardingDismissal>;
