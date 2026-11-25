// Test-only stand-in for `navigating` from $app/state (TC-UX-207): a reactive object with the
// same `to`/`from`/`type` fields, so a test can start and end a navigation. Never import this
// from app code.
type Target = { url: URL } | null;

export const fakeNavigating = $state<{ from: Target; to: Target; type: string | null }>({
	from: null,
	to: null,
	type: null
});
