import { crossfade, fade, type TransitionConfig } from 'svelte/transition';
import { durations, easings, isReducedMotion, REDUCED_MOTION_MAX_MS } from '#lib/design/motion.js';
import type { Applicant } from './types';

/** A card the employer moved on the board, with when its change was sent (`Date.now()`). */
export type BoardMove = { applicant: Applicant; at: number };

export type CardTransition = (
	node: Element,
	params: { key: string }
) => TransitionConfig | (() => TransitionConfig);

/**
 * The applicant board's card motion (design doc §B.10, §Z "Kanban"): a card that moves to
 * another column crossfades from its old place to its new one (`animate:flip` cannot animate
 * across columns). Work areas use standard motion: the standard easing over a medium duration.
 * Under `prefers-reduced-motion` a card only fades, within 200 ms.
 */
export function boardTransitions(): { send: CardTransition; receive: CardTransition } {
	const plainFade = (node: Element) =>
		fade(node, {
			duration: Math.min(durations.short4, REDUCED_MOTION_MAX_MS),
			easing: easings.effects
		});
	const [send, receive] = crossfade({
		duration: durations.medium2,
		easing: easings.standard,
		fallback: plainFade
	});
	return {
		send: (node, params) => (isReducedMotion() ? plainFade(node) : send(node, params)),
		receive: (node, params) => (isReducedMotion() ? plainFade(node) : receive(node, params))
	};
}
