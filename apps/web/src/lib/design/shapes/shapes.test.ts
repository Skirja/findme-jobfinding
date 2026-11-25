import { describe, expect, it } from 'vitest';
import { buildShapes } from '../../../../scripts/shapes/generate.js';
import data from './shapes.json';
import {
	MORPH_SEGMENTS,
	SHAPE_NAMES,
	interpolate,
	morphPath,
	resample,
	resampleShape,
	shapeCubics,
	shapePath,
	toPath,
	type ShapeName
} from './index.js';

const CURATED = [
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
];

type Command = { op: string; args: number[] };

/** Splits an SVG path into commands and their numeric arguments. */
function parsePath(d: string): Command[] {
	const tokens = d.match(/[A-Za-z]|-?\d*\.?\d+(?:e-?\d+)?/g) ?? [];
	const commands: Command[] = [];
	for (const token of tokens) {
		if (/[A-Za-z]/.test(token)) commands.push({ op: token, args: [] });
		else commands[commands.length - 1].args.push(Number(token));
	}
	return commands;
}

/** Points along a flat cubic list (start point, then six numbers per segment). */
function samplePoints(flat: number[], perSegment: number): [number, number][] {
	const points: [number, number][] = [];
	let x0 = flat[0];
	let y0 = flat[1];
	for (let i = 2; i < flat.length; i += 6) {
		const [c0x, c0y, c1x, c1y, x1, y1] = flat.slice(i, i + 6);
		for (let k = 0; k < perSegment; k++) {
			const t = k / perSegment;
			const u = 1 - t;
			points.push([
				u * u * u * x0 + 3 * u * u * t * c0x + 3 * u * t * t * c1x + t * t * t * x1,
				u * u * u * y0 + 3 * u * u * t * c0y + 3 * u * t * t * c1y + t * t * t * y1
			]);
		}
		x0 = x1;
		y0 = y1;
	}
	return points;
}

describe('TC-UX-102 shape library', () => {
	it('TC-UX-102 ships the curated MaterialShapes set', () => {
		expect(SHAPE_NAMES).toEqual(CURATED);
		expect(Object.keys(data.shapes).sort()).toEqual([...CURATED].sort());
	});

	it('TC-UX-102 every shape path is closed, cubic-only and normalised to 0..1', () => {
		for (const name of SHAPE_NAMES) {
			const commands = parsePath(shapePath(name));
			expect(commands[0].op, name).toBe('M');
			expect(commands.at(-1)?.op, name).toBe('Z');
			const middle = commands.slice(1, -1);
			expect(middle.length, name).toBeGreaterThan(2);
			expect(new Set(middle.map((c) => c.op)), name).toEqual(new Set(['C']));
			for (const c of middle) expect(c.args.length, name).toBe(6);

			const values = commands.flatMap((c) => c.args);
			for (const v of values) {
				expect(v, name).toBeGreaterThanOrEqual(0);
				expect(v, name).toBeLessThanOrEqual(1);
			}
			const start = commands[0].args;
			const end = middle.at(-1)!.args.slice(4);
			expect(end[0], name).toBeCloseTo(start[0], 6);
			expect(end[1], name).toBeCloseTo(start[1], 6);

			// normalised(): the larger side of the bounding box spans the whole unit box.
			const xs = values.filter((_, i) => i % 2 === 0);
			const ys = values.filter((_, i) => i % 2 === 1);
			const side = Math.max(Math.max(...xs) - Math.min(...xs), Math.max(...ys) - Math.min(...ys));
			expect(side, name).toBeGreaterThan(0.97);
		}
	});

	it('TC-UX-102 the path and the cubic representation describe the same outline', () => {
		for (const name of SHAPE_NAMES) {
			const fromPath = parsePath(shapePath(name)).flatMap((c) => c.args);
			const cubics = shapeCubics(name);
			expect(cubics.length, name).toBe(fromPath.length);
			cubics.forEach((v, i) => expect(v, name).toBeCloseTo(fromPath[i], 3));
		}
	});

	it('TC-UX-102 resampling to 64 cubics gives the same commands for any two shapes', () => {
		expect(MORPH_SEGMENTS).toBe(64);
		const signatures = SHAPE_NAMES.map((name) => {
			const commands = parsePath(toPath(resampleShape(name)));
			return commands.map((c) => `${c.op}${c.args.length}`).join(' ');
		});
		const expected = ['M2', ...Array.from({ length: 64 }, () => 'C6'), 'Z0'].join(' ');
		for (const signature of signatures) expect(signature).toBe(expected);
		expect(resample(shapeCubics('Pentagon'), 16).length).toBe(2 + 16 * 6);
	});

	it('TC-UX-102 a resampled outline stays on the original shape', () => {
		for (const name of SHAPE_NAMES) {
			const original = samplePoints(shapeCubics(name), 64);
			const resampled = samplePoints(resampleShape(name), 8);
			let worst = 0;
			for (const [x, y] of resampled) {
				let best = Infinity;
				for (const [ox, oy] of original) best = Math.min(best, Math.hypot(x - ox, y - oy));
				worst = Math.max(worst, best);
			}
			expect(worst, name).toBeLessThan(0.01);
		}
	});

	it('TC-UX-102 resampled shapes start at the top so morphs do not twist', () => {
		for (const name of SHAPE_NAMES) {
			const [x, y] = resampleShape(name);
			const angle = Math.atan2(y - 0.5, x - 0.5);
			expect(Math.abs(angle + Math.PI / 2), name).toBeLessThan(0.1);
		}
	});

	it('TC-UX-102 interpolation at t=0 and t=1 returns the source shapes', () => {
		const pairs: [ShapeName, ShapeName][] = [
			['Circle', 'SoftBurst'],
			['Cookie12Sided', 'SoftBurst'],
			['Pill', 'Sunny'],
			['Arch', 'Puffy']
		];
		for (const [from, to] of pairs) {
			const a = resampleShape(from);
			const b = resampleShape(to);
			expect(interpolate(a, b, 0)).toEqual(a);
			expect(interpolate(a, b, 1)).toEqual(b);
			const half = interpolate(a, b, 0.5);
			half.forEach((v, i) => expect(v).toBeCloseTo((a[i] + b[i]) / 2, 10));
			expect(morphPath(from, to, 0)).toBe(toPath(a));
			expect(morphPath(from, to, 1)).toBe(toPath(b));
		}
		expect(() => interpolate([0, 0], [0, 0, 1, 1, 1, 1, 0, 0], 0.5)).toThrow();
	});

	it('TC-UX-102 shapes.json is what the generator produces', () => {
		expect(buildShapes()).toEqual(data);
	});
});
