/**
 * The way back to a job draft after buying a quota (employer-09, employer-10, design doc
 * §B.11). The publish dialog opens billing with the draft as `?next=`; the provider checkout
 * leaves the SPA, so the draft is kept for this tab until the payment result page offers it.
 * Only an unlocalized job path of this app is accepted: never another origin, never an
 * arbitrary page.
 */
const DRAFT_PATH =
	/^\/employer\/jobs\/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const KEY = 'findme.billing.return';

/** `raw` when it is the path of an employer job (`/employer/jobs/<uuid>`), else null. */
export function draftReturn(raw: string | null | undefined): string | null {
	return raw && DRAFT_PATH.test(raw) ? raw : null;
}

/** Keeps the draft for the payment result page of this tab (a no-op without storage). */
export function rememberReturn(path: string | null): void {
	try {
		if (path) sessionStorage.setItem(KEY, path);
		else sessionStorage.removeItem(KEY);
	} catch {
		// Storage can be blocked; the result page then links to billing only.
	}
}

/** The draft kept for this tab, if it is still a valid job path. */
export function recallReturn(): string | null {
	try {
		return draftReturn(sessionStorage.getItem(KEY));
	} catch {
		return null;
	}
}
