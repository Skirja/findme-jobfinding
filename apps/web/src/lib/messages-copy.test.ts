import { describe, expect, it } from 'vitest';
import en from '../../messages/en.json';
import id from '../../messages/id.json';

// U1 (T12, owner decision F.3): product copy follows ai_docs/glossary-id.md. Indonesian copy
// addresses the user as "kamu" everywhere, including the legal pages, and every concept has
// one term per locale. The key-set check of TC-NFR-310 (messages.test.ts) stays as it is;
// this file adds the copy rules and the key order.

type Variant = { match?: Record<string, string> };
type Message = string | Variant[];
type Catalog = Record<string, Message>;

const raw = { id: id as Record<string, unknown>, en: en as Record<string, unknown> };

function catalog(locale: 'id' | 'en'): Catalog {
	return Object.fromEntries(
		Object.entries(raw[locale]).filter(([k]) => k !== '$schema')
	) as Catalog;
}

/** Every text a message can render, with `{placeholders}` removed (they are not copy). */
function texts(msg: Message): string[] {
	const all = typeof msg === 'string' ? [msg] : msg.flatMap((v) => Object.values(v.match ?? {}));
	return all.map((t) => t.replace(/\{\w+\}/g, ''));
}

type Rule = { pattern: RegExp; use: string };

/** Lists `locale:key "match" → use` for every text that breaks a rule. */
function violations(locale: 'id' | 'en', rules: Rule[]): string[] {
	const found: string[] = [];
	for (const [key, msg] of Object.entries(catalog(locale))) {
		for (const text of texts(msg)) {
			for (const { pattern, use } of rules) {
				const hit = text.match(pattern);
				if (hit) found.push(`${locale}:${key} "${hit[0]}" → ${use}`);
			}
		}
	}
	return found;
}

describe('TC-UX-108 copy lint (glossary-id.md)', () => {
	it('TC-UX-108 id copy addresses the user as "kamu", never "Anda"', () => {
		const formal: Rule[] = [
			{ pattern: /\banda(?:lah|nya|pun)?\b/i, use: 'kamu / -mu' },
			{ pattern: /\b(?:saudara|engkau|bapak\/ibu)\b/i, use: 'kamu / -mu' }
		];
		expect(violations('id', formal)).toEqual([]);
	});

	it('TC-UX-108 id copy uses one glossary term per concept', () => {
		const terms: Rule[] = [
			{ pattern: /\bresume\b/i, use: 'CV' },
			{ pattern: /\bskills?\b/i, use: 'keahlian' },
			{ pattern: /\bketerampilan\w*/i, use: 'keahlian' },
			{ pattern: /\bquick apply\b/i, use: 'Lamar cepat' },
			{ pattern: /\b(?:invoice|faktur)\b/i, use: 'tagihan' },
			{ pattern: /\b(?:di|mem)?publikasi\w*/i, use: 'terbit / terbitkan / diterbitkan' },
			{ pattern: /\bemployers?\b/i, use: 'pemberi kerja' },
			{ pattern: /\bseekers?\b/i, use: 'pencari kerja' },
			{ pattern: /\blog ?(?:in|out)\b/i, use: 'masuk / keluar' },
			{ pattern: /\brekruter\b/i, use: 'perekrut' },
			{ pattern: /\b(?:e-mail|surel)\b/i, use: 'email' },
			{ pattern: /\bupload\w*/i, use: 'unggah' },
			{ pattern: /\bdashboard\b/i, use: 'dasbor' },
			// public-23 (U7): the badge reads "Bersponsor", like "Lowongan bersponsor".
			{ pattern: /\bSponsor\b/, use: 'Bersponsor' }
		];
		expect(violations('id', terms)).toEqual([]);
	});

	// glossary-id.md (U4, UI-27, ADR-0038): the dashboard's profile progress says "Tingkat profil"
	// and "Misi berikutnya", never tier, level, rank, quest or tugas. Scoped to the dashboard
	// keys: "level pengalaman" elsewhere is a different concept.
	it('TC-UX-108 id dashboard progress copy uses "tingkat" and "misi"', () => {
		const terms: Rule[] = [
			{ pattern: /\b(?:tier|level|rank)\b/i, use: 'tingkat' },
			{ pattern: /\b(?:quest|tugas)\b/i, use: 'misi' }
		];
		const dashboard = violations('id', terms).filter((v) => v.startsWith('id:seeker_dash_'));
		expect(dashboard).toEqual([]);
	});

	// The listed words only; the full American-spelling sweep is U7 (design doc §C U7, T12).
	it('TC-UX-108 en copy uses US spelling for the checked words and "log in" for signing in', () => {
		const terms: Rule[] = [
			{ pattern: /\b\w*organis\w*/i, use: 'organization' },
			{ pattern: /\b\w*(?:authoris|recognis)\w*/i, use: '-ize spelling' },
			{ pattern: /\blicence\b/i, use: 'license' },
			{ pattern: /\banalys(?:e|ed|ing)\b/i, use: 'analyze' },
			{ pattern: /\bcancell(?:ed|ing)\b/i, use: 'canceled / canceling' },
			{ pattern: /\bsign(?:s|ed|ing)?[ -]in\b/i, use: 'log in / login' }
		];
		expect(violations('en', terms)).toEqual([]);
	});

	it('TC-UX-108 process labels end with one ellipsis character (U+2026), not three dots', () => {
		const dots: Rule[] = [{ pattern: /\.\.\./, use: '…' }];
		expect([...violations('id', dots), ...violations('en', dots)]).toEqual([]);
	});

	it('TC-UX-108 id and en list identical keys in the same order', () => {
		expect(raw.en.$schema).toBe(raw.id.$schema);
		expect(Object.keys(raw.en)).toEqual(Object.keys(raw.id));
	});
});
