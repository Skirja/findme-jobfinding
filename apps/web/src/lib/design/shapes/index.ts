/**
 * FINDME shape library runtime (findme-expressive.md §A.3).
 *
 * The outlines are a build-time port of androidx graphics-shapes / Compose `MaterialShapes`
 * (Apache-2.0, see NOTICE and scripts/shapes/generate.ts); this module only reads the committed
 * `shapes.json` and morphs between outlines. It never builds a `RoundedPolygon`.
 *
 * Cubic lists are flat: the start point, then control0, control1 and end point (six numbers)
 * of every segment, in a 0..1 box, clockwise in y-down coordinates, closed. `shapes.json`
 * stores them as integer thousandths; `shapeCubics` divides them back.
 */
// Only the outlines: a named import keeps the generator note and licence string out of the bundle.
import { shapes as outlines } from './shapes.json';

export const SHAPE_NAMES = [
	'Circle',
	'Cookie12Sided',
	'SoftBurst',
	'Cookie9Sided',
	'Clover4Leaf',
	'Pentagon',
	'Cookie4Sided',
	'Cookie7Sided',
	'Gem',
	'Puffy',
	'Sunny',
	'Pill',
	'Oval',
	'Arch',
	'SemiCircle'
] as const;

export type ShapeName = (typeof SHAPE_NAMES)[number];

/** Segments both outlines are resampled to before a morph. */
export const MORPH_SEGMENTS = 64;

// shapes.json stores thousandths (integers); divide once per shape on first use.
const stored: Record<ShapeName, { cubics: number[] }> = outlines;
const cubics = new Map<ShapeName, number[]>();
const paths = new Map<ShapeName, string>();

/** The exact outline as an SVG path in a 0..1 box (`clipPathUnits="objectBoundingBox"`). */
export function shapePath(name: ShapeName): string {
	let d = paths.get(name);
	if (d === undefined) {
		d = toPath(shapeCubics(name));
		paths.set(name, d);
	}
	return d;
}

/** The exact outline as a flat cubic list. */
export function shapeCubics(name: ShapeName): number[] {
	let flat = cubics.get(name);
	if (flat === undefined) {
		flat = stored[name].cubics.map((v) => v / 1000);
		cubics.set(name, flat);
	}
	return flat;
}

type Segment = [number, number, number, number, number, number, number, number];

function segments(flat: number[]): Segment[] {
	const out: Segment[] = [];
	for (let i = 2; i < flat.length; i += 6) {
		out.push([flat[i - 2], flat[i - 1], ...flat.slice(i, i + 6)] as Segment);
	}
	return out;
}

function point(c: Segment, t: number): [number, number] {
	const u = 1 - t;
	const a = u * u * u;
	const b = 3 * u * u * t;
	const d = 3 * u * t * t;
	const e = t * t * t;
	return [a * c[0] + b * c[2] + d * c[4] + e * c[6], a * c[1] + b * c[3] + d * c[5] + e * c[7]];
}

/** Unit tangent at `t`, from the derivative or, where it vanishes, a nearby secant. */
function tangent(c: Segment, t: number): [number, number] {
	const u = 1 - t;
	let x = 3 * (u * u * (c[2] - c[0]) + 2 * u * t * (c[4] - c[2]) + t * t * (c[6] - c[4]));
	let y = 3 * (u * u * (c[3] - c[1]) + 2 * u * t * (c[5] - c[3]) + t * t * (c[7] - c[5]));
	if (Math.hypot(x, y) < 1e-9) {
		const [ax, ay] = point(c, Math.max(0, t - 1e-3));
		const [bx, by] = point(c, Math.min(1, t + 1e-3));
		x = bx - ax;
		y = by - ay;
	}
	const l = Math.hypot(x, y) || 1;
	return [x / l, y / l];
}

/** The part of `c` between parameters `t0` < `t1`, exactly (de Casteljau). */
function subCurve(c: Segment, t0: number, t1: number): Segment {
	const left = splitAt(c, t1)[0];
	return t1 === 0 ? left : splitAt(left, t0 / t1)[1];
}

function splitAt(c: Segment, t: number): [Segment, Segment] {
	const l = (a: number, b: number) => a + (b - a) * t;
	const [x0, y0, x1, y1, x2, y2, x3, y3] = c;
	const ax = l(x0, x1);
	const ay = l(y0, y1);
	const bx = l(x1, x2);
	const by = l(y1, y2);
	const cx = l(x2, x3);
	const cy = l(y2, y3);
	const dx = l(ax, bx);
	const dy = l(ay, by);
	const ex = l(bx, cx);
	const ey = l(by, cy);
	const fx = l(dx, ex);
	const fy = l(dy, ey);
	return [
		[x0, y0, ax, ay, dx, dy, fx, fy],
		[fx, fy, ex, ey, cx, cy, x3, y3]
	];
}

const STEPS = 32;

/** Arc-length table of one segment: cumulative length at t = k / STEPS. */
function lengthTable(c: Segment): number[] {
	const table = [0];
	let [px, py] = point(c, 0);
	for (let k = 1; k <= STEPS; k++) {
		const [x, y] = point(c, k / STEPS);
		table.push(table[k - 1] + Math.hypot(x - px, y - py));
		px = x;
		py = y;
	}
	return table;
}

/**
 * Resamples a closed outline to `n` cubics of equal arc length, starting at the point that
 * faces the top of the box (angle −90° around the centre), so two resampled outlines can be
 * interpolated number by number without twisting. Pieces inside one source cubic are exact;
 * pieces that straddle a joint are Hermite fits of the tangents on both sides.
 */
export function resample(flat: number[], n: number = MORPH_SEGMENTS): number[] {
	const source = segments(flat);
	const tables = source.map(lengthTable);
	const offsets = [0];
	for (const table of tables) offsets.push(offsets.at(-1)! + table[STEPS]);
	const total = offsets.at(-1)!;

	/** Segment index and parameter at arc length `s` (0 ≤ s ≤ total). */
	const locate = (s: number, atEnd: boolean): [number, number] => {
		let i = 0;
		while (i < source.length - 1 && (atEnd ? offsets[i + 1] < s : offsets[i + 1] <= s)) i++;
		const table = tables[i];
		const local = Math.min(Math.max(s - offsets[i], 0), table[STEPS]);
		let k = 1;
		while (k < STEPS && table[k] < local) k++;
		const span = table[k] - table[k - 1];
		const t = (k - 1 + (span > 0 ? (local - table[k - 1]) / span : 0)) / STEPS;
		return [i, Math.min(Math.max(t, 0), 1)];
	};

	// Start where the outline faces up: the sample closest to −90° around the centre.
	let start = 0;
	let best = Infinity;
	for (let k = 0; k < 720; k++) {
		const s = (total * k) / 720;
		const [i, t] = locate(s, false);
		const [x, y] = point(source[i], t);
		const angle = Math.atan2(y - 0.5, x - 0.5) + Math.PI / 2;
		const diff = Math.abs(Math.atan2(Math.sin(angle), Math.cos(angle)));
		if (diff < best - 1e-9) {
			best = diff;
			start = s;
		}
	}

	const step = total / n;
	const at = (k: number) => (start + k * step) % total;
	const [si, st] = locate(at(0), false);
	const first = point(source[si], st);
	const out = [first[0], first[1]];
	for (let k = 0; k < n; k++) {
		const s0 = at(k);
		let s1 = at(k + 1);
		if (s1 <= s0) s1 = s1 < 1e-12 ? total : s1;
		const [i0, t0] = locate(s0, false);
		const [i1, t1] = locate(s1, true);
		if (i0 === i1 && t1 > t0 && s1 > s0) {
			out.push(...subCurve(source[i0], t0, t1).slice(2));
		} else {
			const [x0, y0] = point(source[i0], t0);
			const [x1, y1] = point(source[i1], t1);
			const [ax, ay] = tangent(source[i0], t0);
			const [bx, by] = tangent(source[i1], t1);
			const h = Math.min(step, Math.hypot(x1 - x0, y1 - y0) * 1.5) / 3;
			out.push(x0 + ax * h, y0 + ay * h, x1 - bx * h, y1 - by * h, x1, y1);
		}
	}
	// Close exactly on the start point.
	out[out.length - 2] = out[0];
	out[out.length - 1] = out[1];
	return out;
}

const resampled = new Map<string, number[]>();

/** `resample(shapeCubics(name), n)`, memoised. */
export function resampleShape(name: ShapeName, n: number = MORPH_SEGMENTS): number[] {
	const key = `${name}:${n}`;
	let value = resampled.get(key);
	if (!value) {
		value = resample(shapeCubics(name), n);
		resampled.set(key, value);
	}
	return value;
}

/** Number-by-number interpolation of two outlines with the same segment count. */
export function interpolate(a: number[], b: number[], t: number): number[] {
	if (a.length !== b.length) throw new Error('Outlines must have the same number of segments');
	if (t === 0) return a.slice();
	if (t === 1) return b.slice();
	return a.map((v, i) => v + (b[i] - v) * t);
}

const format = (v: number) => {
	const r = Math.round(v * 10000) / 10000;
	return String(Object.is(r, -0) ? 0 : r);
};

/** A flat cubic list as an SVG path (`M` + `C`… + `Z`). */
export function toPath(flat: number[]): string {
	let d = `M${format(flat[0])},${format(flat[1])}`;
	for (let i = 2; i < flat.length; i += 6)
		d += `C${flat
			.slice(i, i + 6)
			.map(format)
			.join(',')}`;
	return `${d}Z`;
}

/** The SVG path of `from` morphed toward `to` by `t` (0..1; spring overshoot extrapolates). */
export function morphPath(from: ShapeName, to: ShapeName, t: number): string {
	return toPath(interpolate(resampleShape(from), resampleShape(to), t));
}
