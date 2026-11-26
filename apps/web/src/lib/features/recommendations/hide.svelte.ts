import { tick } from 'svelte';
import { SvelteSet } from 'svelte/reactivity';
import { toast } from 'svelte-sonner';
import { focusAndReveal } from '#lib/components/patterns/focus.js';
import { undoToast } from '#lib/components/patterns/undo-toast.js';
import { m } from '#lib/paraglide/messages.js';
import { recommendationErrorMessage } from './errors';
import { createDismissRecommendation } from './queries';
import type { Recommendation } from './types';

/** The title link of a recommendation card on the page, if it is shown. */
function cardTitle(id: string | undefined): HTMLElement | null {
	if (!id) return null;
	return document.querySelector<HTMLElement>(
		`[data-rec-id="${CSS.escape(id)}"] [data-testid="rec-title"]`
	);
}

/**
 * Hiding a recommendation with an undo window (FR-605, seeker-18): the card leaves the list at
 * once and "Urungkan" brings it back; the dismissal reaches the server only when the 5 s window
 * ends (`undoToast`). Focus moves to the next card (or the previous one, or `fallback`), since
 * the button that started it leaves with its card. Call it while a component initializes.
 */
export function createHiddenRecommendations() {
	const dismiss = createDismissRecommendation();
	const hidden = new SvelteSet<string>();

	return {
		/** Whether a recommendation is hidden in this visit. */
		has: (id: string) => hidden.has(id),
		/**
		 * Hides `rec`; `shown` is the list as it is on screen, so focus can move to a neighbour.
		 */
		async hide(rec: Recommendation, shown: readonly Recommendation[], fallback: string) {
			const at = shown.findIndex((r) => r.id === rec.id);
			const neighbour = shown[at + 1]?.id ?? shown[at - 1]?.id;
			hidden.add(rec.id);
			undoToast(() => dismiss.mutateAsync(rec), {
				message: m.rec_hidden(),
				onundo: () => {
					hidden.delete(rec.id);
					return () => cardTitle(rec.id);
				},
				onerror: (err) => {
					hidden.delete(rec.id);
					toast.error(recommendationErrorMessage(err));
				}
			});
			await tick();
			focusAndReveal(() => cardTitle(neighbour) ?? document.querySelector<HTMLElement>(fallback));
		}
	};
}
