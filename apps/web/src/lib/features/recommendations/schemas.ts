import { z } from 'zod';
import type { Param } from '#lib/url-state.svelte.js';

/** Contract limits of `GET /ai/recommendations` (ADR-0025 §8). */
export const LIMIT_MAX = 50;
export const DEFAULT_LIMIT = 10;
export const DEFAULT_MIN_SCORE = 50;

/** The minimum scores the page offers (0 shows every recommendation). */
export const MIN_SCORE_OPTIONS = [0, 50, 70] as const;

/** The list query, mirroring the `limit` and `min_score` parameters. */
export const recommendationQuerySchema = z.object({
	limit: z.number().int().min(1).max(LIMIT_MAX).default(DEFAULT_LIMIT),
	min_score: z.number().min(0).max(100).default(DEFAULT_MIN_SCORE)
});

export type RecommendationQuery = z.infer<typeof recommendationQuerySchema>;

/**
 * The `min_score` of the URL when it is one of the offered options, so a filter button always
 * shows as pressed; the default otherwise.
 */
export function parseMinScore(raw: string | null): number {
	if (raw === null || raw.trim() === '') return DEFAULT_MIN_SCORE;
	const parsed = recommendationQuerySchema.shape.min_score.safeParse(Number(raw));
	if (!parsed.success) return DEFAULT_MIN_SCORE;
	return (MIN_SCORE_OPTIONS as readonly number[]).includes(parsed.data)
		? parsed.data
		: DEFAULT_MIN_SCORE;
}

/** `?min_score=` for `urlState`: one of the offered options; anything else reads as the default. */
export const minScoreParam: Param<number> = {
	default: DEFAULT_MIN_SCORE,
	parse: (raw) => {
		const score = Number(raw);
		return raw.trim() !== '' && (MIN_SCORE_OPTIONS as readonly number[]).includes(score)
			? score
			: undefined;
	},
	serialize: (value) => String(value)
};
