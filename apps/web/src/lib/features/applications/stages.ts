import type { ShapeName } from '#lib/design/shapes/index.js';
import { m } from '#lib/paraglide/messages.js';
import type { ApplicationStatus } from './types';

/**
 * The shape that marks each stage on the seeker's timeline (design doc §B.8): the outline grows
 * more expressive as the application moves forward. `rejected` is a calm, neutral shape that
 * never moves. The text label next to it always names the stage, so the shape is never the only
 * signal.
 */
export const STAGE_SHAPES: Record<ApplicationStatus, ShapeName> = {
	submitted: 'Circle',
	reviewed: 'Pentagon',
	shortlisted: 'Clover4Leaf',
	interview: 'Cookie9Sided',
	offered: 'SoftBurst',
	rejected: 'Cookie4Sided'
};

/** An in-app follow-up of a status: where the seeker can act on "what's next". */
export interface NextStepLink {
	/** Unlocalized app path. */
	href: string;
	label: () => string;
}

/** What happens next for an application in each status (seeker-16), with an optional link. */
export const NEXT_STEPS: Record<ApplicationStatus, { text: () => string; link?: NextStepLink }> = {
	submitted: { text: m.apps_next_submitted },
	reviewed: { text: m.apps_next_reviewed },
	shortlisted: {
		text: m.apps_next_shortlisted,
		link: { href: '/messages', label: m.apps_next_open_messages }
	},
	interview: {
		text: m.apps_next_interview,
		link: { href: '/messages', label: m.apps_next_open_messages }
	},
	offered: {
		text: m.apps_next_offered,
		link: { href: '/messages', label: m.apps_next_open_messages }
	},
	rejected: {
		text: m.apps_next_rejected,
		link: { href: '/seeker/recommendations', label: m.apps_next_see_recommendations }
	}
};
