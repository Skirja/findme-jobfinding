import { describe, expect, it } from 'vitest';
import en from '../../messages/en.json';
import id from '../../messages/id.json';

// Q3 (NFR-310, FR-1201): the `id` and `en` catalogs are complete. Paraglide compiles a
// message for every key of the base locale (`id`), so a key missing from `en` silently
// falls back to Indonesian; these checks make that a test failure instead.

type Variant = { declarations?: string[]; selectors?: string[]; match?: Record<string, string> };
type Message = string | Variant[];
type Catalog = Record<string, Message>;

const catalogs: Record<'id' | 'en', Catalog> = {
	id: withoutSchema(id as Record<string, unknown>),
	en: withoutSchema(en as Record<string, unknown>)
};

function withoutSchema(raw: Record<string, unknown>): Catalog {
	return Object.fromEntries(Object.entries(raw).filter(([k]) => k !== '$schema')) as Catalog;
}

/** Every text the message can render: the string itself or each variant's match text. */
function texts(msg: Message): string[] {
	if (typeof msg === 'string') return [msg];
	return msg.flatMap((v) => Object.values(v.match ?? {}));
}

function placeholders(text: string): string[] {
	return [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]);
}

/** The values a message shows: every placeholder rendered by any of its texts. */
function inputs(msg: Message): string[] {
	return [...new Set(texts(msg).flatMap(placeholders))].sort();
}

/** Names a variant message may reference: its inputs plus its `local` declarations. */
function declaredNames(msg: Variant[]): Set<string> {
	const names = new Set<string>();
	for (const v of msg) {
		for (const d of v.declarations ?? []) {
			const m = /^(?:input|local)\s+(\w+)/.exec(d);
			if (m) names.add(m[1]);
		}
	}
	return names;
}

describe('TC-NFR-310 id/en message completeness', () => {
	const idKeys = Object.keys(catalogs.id).sort();
	const enKeys = Object.keys(catalogs.en).sort();

	it('TC-NFR-310 both locales define exactly the same keys', () => {
		expect(enKeys.filter((k) => !(k in catalogs.id))).toEqual([]);
		expect(idKeys.filter((k) => !(k in catalogs.en))).toEqual([]);
	});

	it('TC-NFR-310 no message is empty in either locale', () => {
		for (const locale of ['id', 'en'] as const) {
			const empty = Object.entries(catalogs[locale])
				.filter(([, msg]) => texts(msg).length === 0 || texts(msg).some((t) => t.trim() === ''))
				.map(([k]) => `${locale}:${k}`);
			expect(empty).toEqual([]);
		}
	});

	it('TC-NFR-310 both locales show the same values in every message', () => {
		const mismatched = idKeys
			.filter((k) => k in catalogs.en)
			.filter((k) => inputs(catalogs.id[k]).join() !== inputs(catalogs.en[k]).join())
			.map((k) => `${k}: id(${inputs(catalogs.id[k])}) en(${inputs(catalogs.en[k])})`);
		expect(mismatched).toEqual([]);
	});

	it('TC-NFR-310 variant messages only reference declared names', () => {
		const undeclared: string[] = [];
		for (const locale of ['id', 'en'] as const) {
			for (const [k, msg] of Object.entries(catalogs[locale])) {
				if (typeof msg === 'string') continue;
				const names = declaredNames(msg);
				for (const t of texts(msg)) {
					for (const p of placeholders(t)) {
						if (!names.has(p)) undeclared.push(`${locale}:${k}:{${p}}`);
					}
				}
			}
		}
		expect(undeclared).toEqual([]);
	});
});
