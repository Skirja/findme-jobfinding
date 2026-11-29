import { describe, expect, it } from 'vitest';
import en from '../../messages/en.json';
import { m } from '#lib/paraglide/messages.js';

// TC-UX-703 (U7, T12; design doc §C U7): English copy that counts something uses a plural
// variant, so n = 1 reads "1 second", "1 applicant", never "1 seconds". Every en message with
// a counted parameter is rendered with that parameter set to 1 and must not put a plural noun
// right after the number. Configured limits ({max}, {min}, {chars}, …) are never 1 and are
// rendered as 5, so "at most 5 characters" stays valid copy.

/** Parameters that hold a runtime count, which can be 1. */
const COUNTED = new Set([
	'count',
	'n',
	'seconds',
	'minutes',
	'days',
	'years',
	'done',
	'shown',
	'total',
	'used',
	'remaining',
	'answered',
	'correct',
	'points',
	'quantity',
	'jobs'
]);

/** Numeric parameters that are not counts (limits, ordinals, amounts): rendered as 5. */
const OTHER_NUMBERS = new Set([
	'max',
	'min',
	'chars',
	'limit',
	'length',
	'page',
	'step',
	'current',
	'percent',
	'score',
	'grade',
	'mb',
	'number',
	'year',
	'price',
	'amount',
	'sent'
]);

/** Words ending in "s" after a number that are not plural nouns ("s" is the unit). */
const NOT_PLURAL = new Set([
	's',
	'is',
	'has',
	'was',
	'does',
	'needs',
	'status',
	'campus',
	'plus',
	'less'
]);

type Render = (inputs: Record<string, unknown>, options: { locale: 'en' }) => string;
const messages = m as unknown as Record<string, Render>;

function params(message: unknown): string[] {
	const text = JSON.stringify(message);
	const placeholders = [...text.matchAll(/\{([a-z_]+)\}/g)].map((x) => x[1]);
	const inputs = [...text.matchAll(/"input ([a-z_]+)"/g)].map((x) => x[1]);
	return [...new Set([...placeholders, ...inputs])];
}

function inputsFor(names: string[], counted: number): Record<string, unknown> {
	return Object.fromEntries(
		names.map((p) => [p, COUNTED.has(p) ? counted : OTHER_NUMBERS.has(p) ? 5 : 'X'])
	);
}

/** The plural noun that follows a "1" in text, or null. */
function pluralAfterOne(text: string): string | null {
	for (const hit of text.matchAll(/(?<![\d.,])1\+? ((?:[a-z-]+ ){0,2}[a-z]+)\b/gi)) {
		const words = hit[1].split(' ');
		const noun = words.find((w) => /s$/i.test(w) && !NOT_PLURAL.has(w.toLowerCase()));
		if (noun) return hit[0];
	}
	return null;
}

const counted = Object.entries(en as Record<string, unknown>)
	.filter(([key]) => key !== '$schema')
	.map(([key, message]) => ({ key, message, names: params(message) }))
	.filter(({ names }) => names.some((p) => COUNTED.has(p)));

describe('TC-UX-703 English plural forms', () => {
	it('TC-UX-703 the catalog has counted messages to check', () => {
		expect(counted.length).toBeGreaterThan(50);
	});

	it('TC-UX-703 no en message reads "1 <plural noun>" for a count of 1', () => {
		const wrong = counted.flatMap(({ key, names }) => {
			const text = messages[key](inputsFor(names, 1), { locale: 'en' });
			const hit = pluralAfterOne(text);
			return hit ? [`${key}: "${hit}" in "${text}"`] : [];
		});
		expect(wrong).toEqual([]);
	});
});
