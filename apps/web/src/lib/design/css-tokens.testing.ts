// Test-only helpers for the design-token tests (TC-UX-101, TC-UX-103): they read
// `src/routes/layout.css` as text and resolve its custom properties without a CSS engine or
// a colour library. Never import this from app code (it uses node:fs).
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

export const LAYOUT_CSS_PATH = fileURLToPath(new URL('../../routes/layout.css', import.meta.url));

export function readLayoutCss(): string {
	return readFileSync(LAYOUT_CSS_PATH, 'utf8');
}

function stripComments(css: string): string {
	return css.replace(/\/\*[\s\S]*?\*\//g, '');
}

export interface CssBlock {
	/** Selector or at-rule prelude, whitespace-collapsed (`:root`, `.dark`, `@theme inline`). */
	prelude: string;
	/** Raw text between the braces. */
	body: string;
	/** Preludes of the enclosing blocks, outermost first. */
	parents: string[];
}

/** Every `{ … }` block of the stylesheet, nested ones included. */
export function blocks(css: string): CssBlock[] {
	const source = stripComments(css);
	const found: CssBlock[] = [];
	const stack: { prelude: string; start: number }[] = [];
	let segmentStart = 0;
	for (let i = 0; i < source.length; i++) {
		const ch = source[i];
		if (ch === '{') {
			const prelude = source.slice(segmentStart, i).split(';').pop()!.replace(/\s+/g, ' ').trim();
			stack.push({ prelude, start: i + 1 });
			segmentStart = i + 1;
		} else if (ch === '}') {
			const open = stack.pop();
			if (!open) throw new Error(`Unbalanced "}" at ${i}`);
			found.push({
				prelude: open.prelude,
				body: source.slice(open.start, i),
				parents: stack.map((s) => s.prelude)
			});
			segmentStart = i + 1;
		} else if (ch === ';') {
			segmentStart = i + 1;
		}
	}
	if (stack.length) throw new Error('Unbalanced "{" in stylesheet');
	return found;
}

/** Top-level declarations (`name: value`) of a block body; nested blocks are skipped. */
export function declarations(body: string): Map<string, string> {
	let flat = '';
	let depth = 0;
	for (const ch of body) {
		if (ch === '{') depth++;
		else if (ch === '}') depth--;
		else if (depth === 0) flat += ch;
	}
	const out = new Map<string, string>();
	for (const part of flat.split(';')) {
		const idx = part.indexOf(':');
		if (idx < 0) continue;
		const name = part.slice(0, idx).trim();
		const value = part
			.slice(idx + 1)
			.replace(/\s+/g, ' ')
			.trim();
		if (name) out.set(name, value);
	}
	return out;
}

/**
 * Declarations of the top-level blocks whose prelude (or one selector of its selector list) is
 * exactly `prelude`, merged in source order.
 */
export function topLevel(css: string, prelude: string): Map<string, string> {
	const merged = new Map<string, string>();
	for (const b of blocks(css)) {
		const selectors = b.prelude.startsWith('@')
			? [b.prelude]
			: b.prelude.split(',').map((x) => x.trim());
		if (b.parents.length === 0 && selectors.includes(prelude)) {
			for (const [k, v] of declarations(b.body)) merged.set(k, v);
		}
	}
	return merged;
}

/** Static design tokens: the `@theme` and `@theme static` blocks merged. */
export function themeTokens(css: string): Map<string, string> {
	return new Map([...topLevel(css, '@theme'), ...topLevel(css, '@theme static')]);
}

/** Resolves `var(--x)` (with optional fallback) recursively against `vars`. */
export function resolveVars(value: string, vars: Map<string, string>, depth = 0): string {
	if (depth > 20) throw new Error(`var() cycle while resolving "${value}"`);
	const re = /var\(\s*(--[\w-]+)\s*(?:,\s*([^()]*))?\)/;
	let out = value;
	let match = re.exec(out);
	while (match) {
		const [whole, name, fallback] = match;
		const raw = vars.get(name) ?? fallback?.trim();
		if (raw === undefined) throw new Error(`Undefined custom property ${name}`);
		out = out.replace(whole, resolveVars(raw, vars, depth + 1));
		match = re.exec(out);
	}
	return out;
}

export type Rgb = [number, number, number];

/** OKLCH (CSS Color 4) to linear-light sRGB, each channel clamped to 0..1. */
export function oklchToLinearSrgb(l: number, c: number, hDeg: number): Rgb {
	const h = (hDeg * Math.PI) / 180;
	const a = c * Math.cos(h);
	const b = c * Math.sin(h);
	const l_ = l + 0.3963377774 * a + 0.2158037573 * b;
	const m_ = l - 0.1055613458 * a - 0.0638541728 * b;
	const s_ = l - 0.0894841775 * a - 1.291485548 * b;
	const L = l_ ** 3;
	const M = m_ ** 3;
	const S = s_ ** 3;
	const clamp = (x: number) => Math.min(1, Math.max(0, x));
	return [
		clamp(4.0767416621 * L - 3.3077115913 * M + 0.2309699292 * S),
		clamp(-1.2684380046 * L + 2.6097574011 * M - 0.3413193965 * S),
		clamp(-0.0041960863 * L - 0.7034186147 * M + 1.707614701 * S)
	];
}

function srgbToLinear(channel255: number): number {
	const c = channel255 / 255;
	return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
}

export function linearToSrgb255(c: number): number {
	const v = c <= 0.0031308 ? 12.92 * c : 1.055 * c ** (1 / 2.4) - 0.055;
	return Math.round(Math.min(1, Math.max(0, v)) * 255);
}

/** Parses an opaque `oklch(L C H)` (L as number or %) or `#rrggbb` into linear sRGB. */
export function parseColor(value: string): Rgb {
	const v = value.trim();
	const ok = /^oklch\(\s*([\d.]+)(%?)\s+([\d.]+)\s+([\d.]+)(?:deg)?\s*\)$/i.exec(v);
	if (ok) {
		const l = Number(ok[1]) / (ok[2] ? 100 : 1);
		return oklchToLinearSrgb(l, Number(ok[3]), Number(ok[4]));
	}
	const hex = /^#([0-9a-f]{6})$/i.exec(v);
	if (hex) {
		const n = parseInt(hex[1], 16);
		return [srgbToLinear((n >> 16) & 255), srgbToLinear((n >> 8) & 255), srgbToLinear(n & 255)];
	}
	throw new Error(`Not an opaque oklch()/hex colour: "${value}"`);
}

export function relativeLuminance([r, g, b]: Rgb): number {
	return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

export function contrastRatio(a: Rgb, b: Rgb): number {
	const la = relativeLuminance(a);
	const lb = relativeLuminance(b);
	const [hi, lo] = la > lb ? [la, lb] : [lb, la];
	return (hi + 0.05) / (lo + 0.05);
}

export function toHex(rgb: Rgb): string {
	return '#' + rgb.map((c) => linearToSrgb255(c).toString(16).padStart(2, '0')).join('');
}

/** Converts a CSS time (`150ms`, `0.2s`) to milliseconds. */
export function toMs(value: string): number {
	const m = /^([\d.]+)(ms|s)$/.exec(value.trim());
	if (!m) throw new Error(`Not a CSS time: "${value}"`);
	return Number(m[1]) * (m[2] === 's' ? 1000 : 1);
}

/** A CSS `linear()` easing as [output, input-position] stops (position null = to be spread). */
export function parseLinear(value: string): [number, number | null][] {
	const m = /^linear\(([\s\S]*)\)$/.exec(value.trim());
	if (!m) throw new Error(`Not a linear() easing: "${value}"`);
	return m[1].split(',').map((stop) => {
		const [out, at] = stop.trim().split(/\s+/);
		return [Number(out), at === undefined ? null : Number(at.replace('%', '')) / 100];
	});
}

/** A CSS `cubic-bezier(x1, y1, x2, y2)` easing as its four numbers. */
export function parseCubicBezier(value: string): [number, number, number, number] {
	const m = /^cubic-bezier\(([^)]*)\)$/.exec(value.trim());
	if (!m) throw new Error(`Not a cubic-bezier() easing: "${value}"`);
	const n = m[1].split(',').map((x) => Number(x.trim()));
	if (n.length !== 4 || n.some(Number.isNaN)) throw new Error(`Bad cubic-bezier: "${value}"`);
	return n as [number, number, number, number];
}

/**
 * Mirror of Svelte's `Spring` integrator (svelte/src/motion/spring.js `tick_spring`) at a steady
 * 60 fps (dt = 1 frame) from rest at 0 towards 1. Returns the value after each frame, frame 0
 * included. `Spring` itself cannot tick in Node (no requestAnimationFrame).
 */
export function simulateSpring(
	opts: { stiffness: number; damping: number; precision?: number },
	frames: number
): number[] {
	const precision = opts.precision ?? 0.01;
	let last = 0;
	let current = 0;
	const out = [0];
	for (let i = 0; i < frames; i++) {
		const delta = 1 - current;
		const velocity = current - last;
		const acceleration = opts.stiffness * delta - opts.damping * velocity;
		const d = velocity + acceleration;
		last = current;
		current = Math.abs(d) < precision && Math.abs(delta) < precision ? 1 : current + d;
		out.push(current);
	}
	return out;
}
