/*
 * FINDME shape library generator (UX slice U1).
 *
 * Portions of this file are a TypeScript port of androidx graphics-shapes (`RoundedPolygon`,
 * `CornerRounding`, `Cubic`, `Shapes`) and of the shape definitions in androidx Compose
 * Material 3 `MaterialShapes.kt`:
 *
 *   Copyright 2022-2024 The Android Open Source Project
 *
 *   Licensed under the Apache License, Version 2.0 (the "License");
 *   you may not use this file except in compliance with the License.
 *   You may obtain a copy of the License at
 *
 *        http://www.apache.org/licenses/LICENSE-2.0
 *
 *   Unless required by applicable law or agreed to in writing, software
 *   distributed under the License is distributed on an "AS IS" BASIS,
 *   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *   See the License for the specific language governing permissions and
 *   limitations under the License.
 *
 * Sources:
 *   https://github.com/androidx/androidx/tree/androidx-main/graphics/graphics-shapes
 *   https://github.com/androidx/androidx/blob/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/MaterialShapes.kt
 *
 * Changes from the original: ported from Kotlin to TypeScript, double precision instead of
 * Float, only the polygon construction and normalisation are kept (morphing is done at runtime
 * by resampling, see src/lib/design/shapes/index.ts), every outline is emitted clockwise (in
 * y-down screen coordinates) and rounded to three decimals, stored as integer thousandths. See the NOTICE file at the
 * repository root.
 *
 * Run with `pnpm shapes:gen`; it writes src/lib/design/shapes/shapes.json, which is committed.
 * The runtime never runs this code.
 */
import { writeFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';

type Point = { x: number; y: number };
/** anchor0, control0, control1, anchor1 as [x0, y0, c0x, c0y, c1x, c1y, x1, y1]. */
type Cubic = number[];
type Rounding = { radius: number; smoothing: number };
type Feature = { kind: 'corner' | 'edge'; cubics: Cubic[] };
type Polygon = { features: Feature[]; center: Point };
type Transform = (p: Point) => Point;

const DISTANCE_EPSILON = 1e-4;
const UNROUNDED: Rounding = { radius: 0, smoothing: 0 };
const round = (radius: number, smoothing = 0): Rounding => ({ radius, smoothing });

const pt = (x: number, y: number): Point => ({ x, y });
const add = (a: Point, b: Point) => pt(a.x + b.x, a.y + b.y);
const sub = (a: Point, b: Point) => pt(a.x - b.x, a.y - b.y);
const mul = (a: Point, k: number) => pt(a.x * k, a.y * k);
const dot = (a: Point, b: Point) => a.x * b.x + a.y * b.y;
const len = (a: Point) => Math.hypot(a.x, a.y);
const rotate90 = (a: Point) => pt(-a.y, a.x);
const lerp = (a: number, b: number, t: number) => (1 - t) * a + t * b;
const lerpPoint = (a: Point, b: Point, t: number) => pt(lerp(a.x, b.x, t), lerp(a.y, b.y, t));

function direction(a: Point): Point {
	const d = len(a);
	if (!(d > 0)) throw new Error('Cannot take the direction of a zero-length vector');
	return mul(a, 1 / d);
}

// Cubic helpers ------------------------------------------------------------------------------

const cubic = (a0: Point, c0: Point, c1: Point, a1: Point): Cubic => [
	a0.x,
	a0.y,
	c0.x,
	c0.y,
	c1.x,
	c1.y,
	a1.x,
	a1.y
];

function straightLine(x0: number, y0: number, x1: number, y1: number): Cubic {
	return [
		x0,
		y0,
		lerp(x0, x1, 1 / 3),
		lerp(y0, y1, 1 / 3),
		lerp(x0, x1, 2 / 3),
		lerp(y0, y1, 2 / 3),
		x1,
		y1
	];
}

function circularArc(center: Point, p0: Point, p1: Point): Cubic {
	const p0d = direction(sub(p0, center));
	const p1d = direction(sub(p1, center));
	const rotatedP0 = rotate90(p0d);
	const rotatedP1 = rotate90(p1d);
	const clockwise = dot(rotatedP0, sub(p1, center)) >= 0;
	const cosa = dot(p0d, p1d);
	if (cosa > 0.999) return straightLine(p0.x, p0.y, p1.x, p1.y);
	const k =
		((((len(sub(p0, center)) * 4) / 3) * (Math.sqrt(2 * (1 - cosa)) - Math.sqrt(1 - cosa * cosa))) /
			(1 - cosa)) *
		(clockwise ? 1 : -1);
	return cubic(p0, add(p0, mul(rotatedP0, k)), sub(p1, mul(rotatedP1, k)), p1);
}

const reverse = (c: Cubic): Cubic => [c[6], c[7], c[4], c[5], c[2], c[3], c[0], c[1]];

const zeroLength = (c: Cubic) =>
	Math.abs(c[0] - c[6]) < DISTANCE_EPSILON && Math.abs(c[1] - c[7]) < DISTANCE_EPSILON;

function pointOnCurve(c: Cubic, t: number): Point {
	const u = 1 - t;
	const a = u * u * u;
	const b = 3 * t * u * u;
	const d = 3 * t * t * u;
	const e = t * t * t;
	return pt(a * c[0] + b * c[2] + d * c[4] + e * c[6], a * c[1] + b * c[3] + d * c[5] + e * c[7]);
}

function split(c: Cubic, t: number): [Cubic, Cubic] {
	const u = 1 - t;
	const p = pointOnCurve(c, t);
	return [
		[
			c[0],
			c[1],
			c[0] * u + c[2] * t,
			c[1] * u + c[3] * t,
			c[0] * u * u + c[2] * 2 * u * t + c[4] * t * t,
			c[1] * u * u + c[3] * 2 * u * t + c[5] * t * t,
			p.x,
			p.y
		],
		[
			p.x,
			p.y,
			c[2] * u * u + c[4] * 2 * u * t + c[6] * t * t,
			c[3] * u * u + c[5] * 2 * u * t + c[7] * t * t,
			c[4] * u + c[6] * t,
			c[5] * u + c[7] * t,
			c[6],
			c[7]
		]
	];
}

function transformCubic(c: Cubic, f: Transform): Cubic {
	const out: Cubic = [];
	for (let i = 0; i < 8; i += 2) {
		const p = f(pt(c[i], c[i + 1]));
		out.push(p.x, p.y);
	}
	return out;
}

// RoundedCorner (androidx RoundedPolygon.kt) ------------------------------------------------

type Corner = {
	p0: Point;
	p1: Point;
	p2: Point;
	d1: Point;
	d2: Point;
	cornerRadius: number;
	smoothing: number;
	expectedRoundCut: number;
	expectedCut: number;
};

function roundedCorner(p0: Point, p1: Point, p2: Point, rounding: Rounding): Corner {
	const v01 = sub(p0, p1);
	const v21 = sub(p2, p1);
	const d01 = len(v01);
	const d21 = len(v21);
	if (d01 > 0 && d21 > 0) {
		const d1 = mul(v01, 1 / d01);
		const d2 = mul(v21, 1 / d21);
		const cosAngle = dot(d1, d2);
		const sinAngle = Math.sqrt(1 - cosAngle * cosAngle);
		const expectedRoundCut = sinAngle > 1e-3 ? (rounding.radius * (cosAngle + 1)) / sinAngle : 0;
		return {
			p0,
			p1,
			p2,
			d1,
			d2,
			cornerRadius: rounding.radius,
			smoothing: rounding.smoothing,
			expectedRoundCut,
			expectedCut: (1 + rounding.smoothing) * expectedRoundCut
		};
	}
	return {
		p0,
		p1,
		p2,
		d1: pt(0, 0),
		d2: pt(0, 0),
		cornerRadius: 0,
		smoothing: 0,
		expectedRoundCut: 0,
		expectedCut: 0
	};
}

function actualSmoothing(c: Corner, allowedCut: number): number {
	if (allowedCut > c.expectedCut) return c.smoothing;
	if (allowedCut > c.expectedRoundCut)
		return (c.smoothing * (allowedCut - c.expectedRoundCut)) / (c.expectedCut - c.expectedRoundCut);
	return 0;
}

function lineIntersection(p0: Point, d0: Point, p1: Point, d1: Point): Point | null {
	const rotatedD1 = rotate90(d1);
	const den = dot(d0, rotatedD1);
	if (Math.abs(den) < DISTANCE_EPSILON) return null;
	const num = dot(sub(p1, p0), rotatedD1);
	if (Math.abs(den) < DISTANCE_EPSILON * Math.abs(num)) return null;
	return add(p0, mul(d0, num / den));
}

function flankingCurve(
	actualRoundCut: number,
	smoothing: number,
	corner: Point,
	sideStart: Point,
	circleSegmentIntersection: Point,
	otherCircleSegmentIntersection: Point,
	circleCenter: Point,
	actualR: number
): Cubic {
	const sideDirection = direction(sub(sideStart, corner));
	const curveStart = add(corner, mul(sideDirection, actualRoundCut * (1 + smoothing)));
	const p = lerpPoint(
		circleSegmentIntersection,
		mul(add(circleSegmentIntersection, otherCircleSegmentIntersection), 0.5),
		smoothing
	);
	const curveEnd = add(circleCenter, mul(direction(sub(p, circleCenter)), actualR));
	const circleTangent = rotate90(sub(curveEnd, circleCenter));
	const anchorEnd =
		lineIntersection(sideStart, sideDirection, curveEnd, circleTangent) ??
		circleSegmentIntersection;
	const anchorStart = mul(add(curveStart, mul(anchorEnd, 2)), 1 / 3);
	return cubic(curveStart, anchorStart, anchorEnd, curveEnd);
}

function cornerCubics(c: Corner, allowedCut0: number, allowedCut1: number): Cubic[] {
	const allowedCut = Math.min(allowedCut0, allowedCut1);
	if (
		c.expectedRoundCut < DISTANCE_EPSILON ||
		allowedCut < DISTANCE_EPSILON ||
		c.cornerRadius < DISTANCE_EPSILON
	) {
		return [straightLine(c.p1.x, c.p1.y, c.p1.x, c.p1.y)];
	}
	const actualRoundCut = Math.min(allowedCut, c.expectedRoundCut);
	const smoothing0 = actualSmoothing(c, allowedCut0);
	const smoothing1 = actualSmoothing(c, allowedCut1);
	const actualR = (c.cornerRadius * actualRoundCut) / c.expectedRoundCut;
	const centerDistance = Math.sqrt(actualR * actualR + actualRoundCut * actualRoundCut);
	const center = add(c.p1, mul(direction(mul(add(c.d1, c.d2), 0.5)), centerDistance));
	const circleIntersection0 = add(c.p1, mul(c.d1, actualRoundCut));
	const circleIntersection2 = add(c.p1, mul(c.d2, actualRoundCut));
	const flanking0 = flankingCurve(
		actualRoundCut,
		smoothing0,
		c.p1,
		c.p0,
		circleIntersection0,
		circleIntersection2,
		center,
		actualR
	);
	const flanking2 = reverse(
		flankingCurve(
			actualRoundCut,
			smoothing1,
			c.p1,
			c.p2,
			circleIntersection2,
			circleIntersection0,
			center,
			actualR
		)
	);
	return [
		flanking0,
		circularArc(center, pt(flanking0[6], flanking0[7]), pt(flanking2[0], flanking2[1])),
		flanking2
	];
}

// RoundedPolygon -----------------------------------------------------------------------------

function calculateCenter(vertices: number[]): Point {
	let x = 0;
	let y = 0;
	for (let i = 0; i < vertices.length; i += 2) {
		x += vertices[i];
		y += vertices[i + 1];
	}
	const n = vertices.length / 2;
	return pt(x / n, y / n);
}

function roundedPolygon(
	vertices: number[],
	rounding: Rounding = UNROUNDED,
	perVertexRounding: Rounding[] | null = null,
	center: Point | null = null
): Polygon {
	if (vertices.length < 6) throw new Error('Polygons must have at least 3 vertices');
	const n = vertices.length / 2;
	const vertex = (i: number) => pt(vertices[i * 2], vertices[i * 2 + 1]);
	const corners: Corner[] = [];
	for (let i = 0; i < n; i++) {
		corners.push(
			roundedCorner(
				vertex((i + n - 1) % n),
				vertex(i),
				vertex((i + 1) % n),
				perVertexRounding?.[i] ?? rounding
			)
		);
	}
	const cutAdjusts: [number, number][] = [];
	for (let ix = 0; ix < n; ix++) {
		const next = corners[(ix + 1) % n];
		const expectedRoundCut = corners[ix].expectedRoundCut + next.expectedRoundCut;
		const expectedCut = corners[ix].expectedCut + next.expectedCut;
		const sideSize = len(sub(vertex(ix), vertex((ix + 1) % n)));
		if (expectedRoundCut > sideSize) cutAdjusts.push([sideSize / expectedRoundCut, 0]);
		else if (expectedCut > sideSize)
			cutAdjusts.push([1, (sideSize - expectedRoundCut) / (expectedCut - expectedRoundCut)]);
		else cutAdjusts.push([1, 1]);
	}
	const cornerCurves: Cubic[][] = [];
	for (let i = 0; i < n; i++) {
		const allowed: number[] = [];
		for (let delta = 0; delta <= 1; delta++) {
			const [roundCutRatio, cutRatio] = cutAdjusts[(i + n - 1 + delta) % n];
			allowed.push(
				corners[i].expectedRoundCut * roundCutRatio +
					(corners[i].expectedCut - corners[i].expectedRoundCut) * cutRatio
			);
		}
		cornerCurves.push(cornerCubics(corners[i], allowed[0], allowed[1]));
	}
	const features: Feature[] = [];
	for (let i = 0; i < n; i++) {
		const last = cornerCurves[i].at(-1)!;
		const first = cornerCurves[(i + 1) % n][0];
		features.push({ kind: 'corner', cubics: cornerCurves[i] });
		features.push({ kind: 'edge', cubics: [straightLine(last[6], last[7], first[0], first[1])] });
	}
	return { features, center: center ?? calculateCenter(vertices) };
}

/** androidx `RoundedPolygon.cubics`: the closed outline, zero-length curves removed. */
function polygonCubics(polygon: Polygon): Cubic[] {
	const { features } = polygon;
	const out: Cubic[] = [];
	let firstCubic: Cubic | null = null;
	let lastCubic: Cubic | null = null;
	let splitStart: Cubic[] | null = null;
	let splitEnd: Cubic[] | null = null;
	if (features.length > 0 && features[0].cubics.length === 3) {
		const [start, end] = split(features[0].cubics[1], 0.5);
		splitStart = [features[0].cubics[0], start];
		splitEnd = [end, features[0].cubics[2]];
	}
	for (let i = 0; i <= features.length; i++) {
		let featureCubics: Cubic[];
		if (i === 0 && splitEnd) featureCubics = splitEnd;
		else if (i === features.length) {
			if (!splitStart) break;
			featureCubics = splitStart;
		} else featureCubics = features[i].cubics;
		for (const c of featureCubics) {
			if (!zeroLength(c)) {
				if (lastCubic) out.push(lastCubic);
				lastCubic = c;
				firstCubic ??= c;
			} else if (lastCubic) {
				lastCubic = [...lastCubic];
				lastCubic[6] = c[6];
				lastCubic[7] = c[7];
			}
		}
	}
	if (lastCubic && firstCubic) {
		out.push([...lastCubic.slice(0, 6), firstCubic[0], firstCubic[1]]);
	}
	return out;
}

function transformed(polygon: Polygon, f: Transform): Polygon {
	return {
		features: polygon.features.map((feature) => ({
			kind: feature.kind,
			cubics: feature.cubics.map((c) => transformCubic(c, f))
		})),
		center: f(polygon.center)
	};
}

/** androidx `normalized()`: fit into the unit square, centred, using approximate bounds. */
function normalized(polygon: Polygon): Polygon {
	let minX = Infinity;
	let minY = Infinity;
	let maxX = -Infinity;
	let maxY = -Infinity;
	for (const c of polygonCubics(polygon)) {
		for (let i = 0; i < 8; i += 2) {
			minX = Math.min(minX, c[i]);
			maxX = Math.max(maxX, c[i]);
			minY = Math.min(minY, c[i + 1]);
			maxY = Math.max(maxY, c[i + 1]);
		}
	}
	const width = maxX - minX;
	const height = maxY - minY;
	const side = Math.max(width, height);
	const offsetX = (side - width) / 2 - minX;
	const offsetY = (side - height) / 2 - minY;
	return transformed(polygon, (p) => pt((p.x + offsetX) / side, (p.y + offsetY) / side));
}

// Shapes.kt factories ------------------------------------------------------------------------

const radial = (radius: number, angle: number) =>
	pt(Math.cos(angle) * radius, Math.sin(angle) * radius);

function regularVertices(numVertices: number, radius: number): number[] {
	const out: number[] = [];
	for (let i = 0; i < numVertices; i++) {
		const v = radial(radius, (Math.PI / numVertices) * 2 * i);
		out.push(v.x, v.y);
	}
	return out;
}

function regularPolygon(
	numVertices: number,
	rounding: Rounding = UNROUNDED,
	perVertexRounding: Rounding[] | null = null,
	radius = 1
): Polygon {
	return roundedPolygon(
		regularVertices(numVertices, radius),
		rounding,
		perVertexRounding,
		pt(0, 0)
	);
}

function circle(numVertices = 8, radius = 1): Polygon {
	const polygonRadius = radius / Math.cos(Math.PI / numVertices);
	return regularPolygon(numVertices, round(radius), null, polygonRadius);
}

function rectangle(width: number, height: number, perVertexRounding: Rounding[]): Polygon {
	const l = -width / 2;
	const t = -height / 2;
	const r = width / 2;
	const b = height / 2;
	return roundedPolygon([r, b, l, b, l, t, r, t], UNROUNDED, perVertexRounding, pt(0, 0));
}

function star(numVerticesPerRadius: number, innerRadius: number, rounding: Rounding): Polygon {
	const out: number[] = [];
	for (let i = 0; i < numVerticesPerRadius; i++) {
		const outer = radial(1, (Math.PI / numVerticesPerRadius) * 2 * i);
		const inner = radial(innerRadius, (Math.PI / numVerticesPerRadius) * (2 * i + 1));
		out.push(outer.x, outer.y, inner.x, inner.y);
	}
	return roundedPolygon(out, rounding, null, pt(0, 0));
}

// MaterialShapes.kt --------------------------------------------------------------------------

/** Compose `Matrix().rotateZ(degrees)` applied to a 2D point. */
const rotate = (degrees: number): Transform => {
	const a = (degrees * Math.PI) / 180;
	return (p) => pt(p.x * Math.cos(a) - p.y * Math.sin(a), p.x * Math.sin(a) + p.y * Math.cos(a));
};
const scale =
	(sx: number, sy: number): Transform =>
	(p) =>
		pt(p.x * sx, p.y * sy);

type PointNRound = { o: Point; r: Rounding };
const pnr = (x: number, y: number, r: Rounding = UNROUNDED): PointNRound => ({ o: pt(x, y), r });

function doRepeat(points: PointNRound[], reps: number, center: Point, mirroring: boolean) {
	const out: PointNRound[] = [];
	if (mirroring) {
		const angles = points.map(
			(p) => (Math.atan2(p.o.y - center.y, p.o.x - center.x) * 180) / Math.PI
		);
		const distances = points.map((p) => len(sub(p.o, center)));
		const actualReps = reps * 2;
		const sectionAngle = 360 / actualReps;
		for (let it = 0; it < actualReps; it++) {
			for (let index = 0; index < points.length; index++) {
				const i = it % 2 === 0 ? index : points.length - 1 - index;
				if (i > 0 || it % 2 === 0) {
					const a =
						((sectionAngle * it +
							(it % 2 === 0 ? angles[i] : sectionAngle - angles[i] + 2 * angles[0])) *
							Math.PI) /
						180;
					out.push({
						o: add(mul(pt(Math.cos(a), Math.sin(a)), distances[i]), center),
						r: points[i].r
					});
				}
			}
		}
		return out;
	}
	const np = points.length;
	for (let it = 0; it < np * reps; it++) {
		const angle = (Math.floor(it / np) * 360) / reps;
		const p = add(rotate(angle)(sub(points[it % np].o, center)), center);
		out.push({ o: p, r: points[it % np].r });
	}
	return out;
}

function customPolygon(points: PointNRound[], reps: number, mirroring = false): Polygon {
	const center = pt(0.5, 0.5);
	const actual = doRepeat(points, reps, center, mirroring);
	return roundedPolygon(
		actual.flatMap((p) => [p.o.x, p.o.y]),
		UNROUNDED,
		actual.map((p) => p.r),
		center
	);
}

const r15 = round(0.15);
const r20 = round(0.2);
const r50 = round(0.5);
const r100 = round(1);

/** The curated subset of MaterialShapes (findme-expressive.md §A.3), in this order. */
const DEFINITIONS: Record<string, () => Polygon> = {
	Circle: () => circle(10),
	Cookie12Sided: () => transformed(star(12, 0.8, r50), rotate(-90)),
	SoftBurst: () =>
		customPolygon([pnr(0.193, 0.277, round(0.053)), pnr(0.176, 0.055, round(0.053))], 10),
	Cookie9Sided: () => transformed(star(9, 0.8, r50), rotate(-90)),
	Clover4Leaf: () => customPolygon([pnr(0.5, 0.074), pnr(0.725, -0.099, round(0.476))], 4, true),
	Pentagon: () =>
		customPolygon(
			[
				pnr(0.5, -0.009, round(0.172)),
				pnr(1.03, 0.365, round(0.164)),
				pnr(0.828, 0.97, round(0.169))
			],
			1,
			true
		),
	Cookie4Sided: () =>
		customPolygon([pnr(1.237, 1.236, round(0.258)), pnr(0.5, 0.918, round(0.233))], 4),
	Cookie7Sided: () => transformed(star(7, 0.75, r50), rotate(-90)),
	Gem: () =>
		customPolygon(
			[
				pnr(0.499, 1.023, round(0.241, 0.778)),
				pnr(-0.005, 0.792, round(0.208)),
				pnr(0.073, 0.258, round(0.228)),
				pnr(0.433, -0.0, round(0.491))
			],
			1,
			true
		),
	Puffy: () =>
		transformed(
			customPolygon(
				[
					pnr(0.5, 0.053),
					pnr(0.545, -0.04, round(0.405)),
					pnr(0.67, -0.035, round(0.426)),
					pnr(0.717, 0.066, round(0.574)),
					pnr(0.722, 0.128),
					pnr(0.777, 0.002, round(0.36)),
					pnr(0.914, 0.149, round(0.66)),
					pnr(0.926, 0.289, round(0.66)),
					pnr(0.881, 0.346),
					pnr(0.94, 0.344, round(0.126)),
					pnr(1.003, 0.437, round(0.255))
				],
				2,
				true
			),
			scale(1, 0.742)
		),
	Sunny: () => star(8, 0.8, r15),
	Pill: () =>
		customPolygon(
			[pnr(0.961, 0.039, round(0.426)), pnr(1.001, 0.428), pnr(1.0, 0.609, r100)],
			2,
			true
		),
	Oval: () => transformed(transformed(circle(), scale(1, 0.64)), rotate(-45)),
	Arch: () => transformed(regularPolygon(4, UNROUNDED, [r100, r100, r20, r20]), rotate(-135)),
	SemiCircle: () => rectangle(1.6, 1, [r20, r20, r100, r100])
};

// Output -------------------------------------------------------------------------------------

// Stored as integers in thousandths: the file (and the bundle) is smaller without the "0."
// prefixes, and the runtime divides by PRECISION to get the same three-decimal values back.
export const PRECISION = 1000;
const fixed = (v: number) => {
	const r = Math.round(v * PRECISION);
	return Object.is(r, -0) ? 0 : r;
};

/** Signed area of the outline's anchor polygon; positive is clockwise in y-down coordinates. */
function signedArea(cubics: Cubic[]): number {
	let area = 0;
	for (const c of cubics) area += c[0] * c[7] - c[6] * c[1];
	return area / 2;
}

/** Flat cubic list: start point, then control0, control1 and end point of every segment. */
function flatten(cubics: Cubic[]): number[] {
	const oriented = signedArea(cubics) < 0 ? cubics.map(reverse).reverse() : cubics;
	const flat = [oriented[0][0], oriented[0][1]];
	for (const c of oriented) flat.push(...c.slice(2));
	const out = flat.map(fixed);
	// Close exactly: the last end point is the start point after rounding too.
	out[out.length - 2] = out[0];
	out[out.length - 1] = out[1];
	return out;
}

/**
 * Only the flat cubic list is stored, in thousandths of the 0..1 box; the runtime divides it
 * back and builds the SVG path from it (`toPath`).
 */
export type ShapeData = { cubics: number[] };
export type ShapesFile = {
	generator: string;
	license: string;
	shapes: Record<string, ShapeData>;
};

export function buildShapes(): ShapesFile {
	const shapes: Record<string, ShapeData> = {};
	for (const [name, define] of Object.entries(DEFINITIONS)) {
		const cubics = flatten(polygonCubics(normalized(define())));
		shapes[name] = { cubics };
	}
	return {
		generator:
			'scripts/shapes/generate.ts (port of androidx graphics-shapes and Compose MaterialShapes, Apache-2.0; see NOTICE). Do not edit by hand: run pnpm shapes:gen.',
		license: 'Apache-2.0',
		shapes
	};
}

async function main() {
	const target = fileURLToPath(new URL('../../src/lib/design/shapes/shapes.json', import.meta.url));
	const { format, resolveConfig } = await import('prettier');
	const options = (await resolveConfig(target)) ?? {};
	const json = await format(JSON.stringify(buildShapes()), { ...options, filepath: target });
	await writeFile(target, json);
	process.stdout.write(`Wrote ${Object.keys(DEFINITIONS).length} shapes to ${target}\n`);
}

if (import.meta.main) await main();
