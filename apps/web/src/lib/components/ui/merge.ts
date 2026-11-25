import { cnMerge, createTV, type CnOptions } from 'tailwind-variants';

/**
 * Class-merge scales for the FINDME Expressive tokens (layout.css `@theme`). Without them the
 * merger reads `text-label-lg` as a text colour (so it drops `text-primary-foreground`, or the
 * other way round) and never lets `rounded-none` override `rounded-shape-md`.
 */
export const twMergeConfig = {
	extend: {
		theme: {
			text: [
				'display-hero',
				'display-lg',
				'display-md',
				'display-sm',
				'headline-lg',
				'headline-md',
				'headline-sm',
				'title-lg',
				'title-md',
				'title-sm',
				'body-lg',
				'body-md',
				'body-sm',
				'label-lg',
				'label-md',
				'label-sm'
			],
			radius: [
				'shape-none',
				'shape-xs',
				'shape-sm',
				'shape-md',
				'shape-lg',
				'shape-lg-plus',
				'shape-xl',
				'shape-xl-plus',
				'shape-2xl',
				'shape-full'
			],
			shadow: ['e1', 'e2', 'e3', 'e4', 'e5'],
			ease: [
				'standard',
				'standard-decel',
				'standard-accel',
				'emphasized',
				'emph-decel',
				'emph-accel',
				'spring-fast',
				'spring',
				'effects'
			]
		}
	}
};

/**
 * `clsx` + conflict resolution that knows the design tokens. It runs on the merge engine that
 * `tv()` already ships, so the app carries one engine and one compiled config, not two.
 */
export function cn(...classes: CnOptions): string {
	return cnMerge(...classes)({ twMergeConfig }) ?? '';
}

/** `tv()` whose merge step knows the design tokens. */
export const tv = createTV({ twMergeConfig });
