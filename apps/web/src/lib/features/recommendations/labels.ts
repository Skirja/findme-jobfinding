/** Score bands of the match badge. */
export type ScoreBand = 'high' | 'medium' | 'low';

/** 75 and up is a strong match, 50 and up a fair one (the default minimum), below that weak. */
export function scoreBand(score: number): ScoreBand {
	if (score >= 75) return 'high';
	if (score >= 50) return 'medium';
	return 'low';
}

/**
 * A score as shown on the badge: whole numbers, rounded down, so a badge never shows a value a
 * score filter would exclude (49.6 reads 49, not 50).
 */
export function scoreText(score: number): string {
	return String(Math.floor(score));
}
