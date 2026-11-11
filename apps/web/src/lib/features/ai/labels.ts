import { m } from '#lib/paraglide/messages.js';
import type { Priority, ResourceType, Suggestion, SuggestionType } from './types';

/** Severities and priorities, most important first. */
export const PRIORITIES: readonly Priority[] = ['high', 'medium', 'low'];

export function priorityLabel(p: Priority): string {
	switch (p) {
		case 'high':
			return m.ai_priority_high();
		case 'medium':
			return m.ai_priority_medium();
		default:
			return m.ai_priority_low();
	}
}

export function suggestionTypeLabel(t: SuggestionType): string {
	switch (t) {
		case 'keyword':
			return m.ai_type_keyword();
		case 'format':
			return m.ai_type_format();
		case 'length':
			return m.ai_type_length();
		case 'section':
			return m.ai_type_section();
		default:
			return m.ai_type_content();
	}
}

export function resourceTypeLabel(t: ResourceType): string {
	switch (t) {
		case 'course':
			return m.ai_res_course();
		case 'book':
			return m.ai_res_book();
		case 'doc':
			return m.ai_res_doc();
		case 'article':
			return m.ai_res_article();
		default:
			return m.ai_res_video();
	}
}

/** Score bands of the gauge: 0–49 low, 50–74 fair, 75–100 good. */
export type ScoreBand = 'low' | 'fair' | 'good';

export function scoreBand(score: number): ScoreBand {
	if (score >= 75) return 'good';
	if (score >= 50) return 'fair';
	return 'low';
}

export function scoreBandLabel(b: ScoreBand): string {
	switch (b) {
		case 'good':
			return m.ai_band_good();
		case 'fair':
			return m.ai_band_fair();
		default:
			return m.ai_band_low();
	}
}

/** Suggestions grouped by severity, high first; empty groups are left out (FR-613). */
export function bySeverity(list: Suggestion[]): { severity: Priority; items: Suggestion[] }[] {
	return PRIORITIES.map((severity) => ({
		severity,
		items: list.filter((s) => s.severity === severity)
	})).filter((g) => g.items.length > 0);
}

/** A safe external link: only http(s) URLs are rendered as links. */
export function safeUrl(url: string): string | null {
	try {
		const u = new URL(url);
		return u.protocol === 'https:' || u.protocol === 'http:' ? u.href : null;
	} catch {
		return null;
	}
}
