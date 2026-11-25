// FINDME Expressive motion presets (ai_docs/design/findme-expressive.md §A.6, tokens.md).
// The CSS side lives in src/routes/layout.css (`--ease-*`, `--dur-*`); TC-UX-103 keeps both in
// step. Spatial changes (position, size, shape) use a `Spring`; colour and opacity changes use
// a `Tween` with the effects easing, never a spring. Under `prefers-reduced-motion: reduce`
// every helper falls back to a fade of at most 200 ms without overshoot.
import { prefersReducedMotion } from 'svelte/motion';

export type Easing = (t: number) => number;

export interface SpringPreset {
	readonly stiffness: number;
	readonly damping: number;
}

export interface TweenPreset {
	readonly duration: number;
	readonly easing: Easing;
}

/** Longest motion allowed when the user prefers reduced motion (WCAG 2.3.3, §A.6). */
export const REDUCED_MOTION_MAX_MS = 200;

/** Durations in ms, mirroring the `--dur-*` custom properties of layout.css. */
export const durations = {
	short1: 50,
	short2: 100,
	short3: 150,
	short4: 200,
	medium1: 250,
	medium2: 300,
	medium3: 350,
	medium4: 400,
	long1: 450,
	long2: 500,
	long3: 550,
	long4: 600,
	springFast: 360,
	springDefault: 435,
	springSlow: 600,
	effectsFast: 150,
	effectsDefault: 231,
	effectsSlow: 326
} as const;

/** One `linear()` stop: an output value and, optionally, its input position (0..1). */
export type LinearStop = number | readonly [number, number | null];

/**
 * Builds an easing with the semantics of the CSS `linear()` function: a missing first/last
 * position is 0/1, positions never go backwards, and stops without a position are spread
 * evenly between their neighbours.
 */
export function linearEasing(stops: readonly LinearStop[]): Easing {
	if (stops.length < 2) throw new Error('linear() needs at least two stops');
	const values = stops.map((s) => (typeof s === 'number' ? s : s[0]));
	const given = stops.map((s) => (typeof s === 'number' ? null : s[1]));
	const positions: (number | null)[] = [...given];
	if (positions[0] === null) positions[0] = 0;
	if (positions[positions.length - 1] === null) positions[positions.length - 1] = 1;
	let highest = -Infinity;
	for (let i = 0; i < positions.length; i++) {
		const p = positions[i];
		if (p === null) continue;
		highest = Math.max(highest, p);
		positions[i] = highest;
	}
	for (let i = 1; i < positions.length; i++) {
		if (positions[i] !== null) continue;
		const from = i - 1;
		let to = i;
		while (positions[to] === null) to++;
		const start = positions[from] as number;
		const end = positions[to] as number;
		for (let k = from + 1; k < to; k++) {
			positions[k] = start + ((end - start) * (k - from)) / (to - from);
		}
		i = to;
	}
	const xs = positions as number[];
	return (t) => {
		if (t <= xs[0]) return values[0];
		if (t >= xs[xs.length - 1]) return values[values.length - 1];
		let i = 0;
		while (i < xs.length - 2 && t >= xs[i + 1]) i++;
		const span = xs[i + 1] - xs[i];
		if (span === 0) return values[i + 1];
		return values[i] + ((values[i + 1] - values[i]) * (t - xs[i])) / span;
	};
}

/** The CSS `cubic-bezier(x1, y1, x2, y2)` timing function. */
export function cubicBezier(x1: number, y1: number, x2: number, y2: number): Easing {
	const cx = 3 * x1;
	const bx = 3 * (x2 - x1) - cx;
	const ax = 1 - cx - bx;
	const cy = 3 * y1;
	const by = 3 * (y2 - y1) - cy;
	const ay = 1 - cy - by;
	const sampleX = (u: number) => ((ax * u + bx) * u + cx) * u;
	const sampleY = (u: number) => ((ay * u + by) * u + cy) * u;
	const slopeX = (u: number) => (3 * ax * u + 2 * bx) * u + cx;
	const solve = (x: number) => {
		let u = x;
		for (let i = 0; i < 8; i++) {
			const err = sampleX(u) - x;
			if (Math.abs(err) < 1e-7) return u;
			const d = slopeX(u);
			if (Math.abs(d) < 1e-6) break;
			u -= err / d;
		}
		let lo = 0;
		let hi = 1;
		u = x;
		for (let i = 0; i < 40; i++) {
			const v = sampleX(u);
			if (Math.abs(v - x) < 1e-7) break;
			if (v < x) lo = u;
			else hi = u;
			u = (lo + hi) / 2;
		}
		return u;
	};
	return (t) => (t <= 0 ? 0 : t >= 1 ? 1 : sampleY(solve(t)));
}

/** JS twins of the `--ease-*` tokens, for `Tween` and `svelte/transition`. */
export const easings = {
	standard: cubicBezier(0.2, 0, 0, 1),
	standardDecel: cubicBezier(0, 0, 0, 1),
	standardAccel: cubicBezier(0.3, 0, 1, 1),
	emphasized: linearEasing([
		[0, null],
		[0.003, 0.02],
		[0.013, 0.04],
		[0.03, 0.06],
		[0.056, 0.08],
		[0.093, 0.1],
		[0.146, 0.12],
		[0.222, 0.14],
		[0.4, 0.167],
		[0.586, 0.19],
		[0.674, 0.21],
		[0.732, 0.23],
		[0.773, 0.25],
		[0.84, 0.3],
		[0.883, 0.35],
		[0.912, 0.4],
		[0.951, 0.5],
		[0.973, 0.6],
		[0.987, 0.7],
		[0.995, 0.8],
		[1, 1]
	]),
	emphDecel: cubicBezier(0.05, 0.7, 0.1, 1),
	emphAccel: cubicBezier(0.3, 0, 0.8, 0.15),
	/** M3 expressive fast spatial spring (stiffness 800, damping ratio 0.6) over 360 ms. */
	springFast: linearEasing([
		0, 0.105, 0.331, 0.581, 0.797, 0.952, 1.045, 1.088, 1.094, 1.079, 1.056, 1.033, 1.014, 1.001,
		0.994, 0.991, 0.991, 0.993, 0.995, 0.997, 1
	]),
	/** M3 expressive default/slow spatial spring (damping ratio 0.8) over 435/600 ms. */
	spring: linearEasing([
		0, 0.072, 0.227, 0.406, 0.573, 0.712, 0.82, 0.898, 0.951, 0.984, 1.003, 1.012, 1.015, 1.015,
		1.013, 1.01, 1.007, 1.005, 1.003, 1.002, 1
	]),
	/** M3 effects spring (critically damped): colour and opacity, never overshoots. */
	effects: linearEasing([
		0, 0.18, 0.454, 0.67, 0.811, 0.896, 0.944, 0.97, 0.985, 0.992, 0.996, 0.998, 1
	])
} as const satisfies Record<string, Easing>;

/**
 * `Spring` options calibrated against the M3 curves for Svelte's 60 fps integrator (tokens.md
 * "Spring calibration"): fast/default/slow spatial for bounds and shape changes, standard for
 * utilitarian movement without visible bounce.
 */
export const springs = {
	fastSpatial: { stiffness: 0.136, damping: 0.393 },
	defaultSpatial: { stiffness: 0.068, damping: 0.361 },
	slowSpatial: { stiffness: 0.04, damping: 0.287 },
	standard: { stiffness: 0.104, damping: 0.468 }
} as const satisfies Record<string, SpringPreset>;

export type SpringName = keyof typeof springs;

/** `Tween` options for effects (colour, opacity). */
export const tweens = {
	effectsFast: { duration: durations.effectsFast, easing: easings.effects },
	effectsDefault: { duration: durations.effectsDefault, easing: easings.effects },
	effectsSlow: { duration: durations.effectsSlow, easing: easings.effects }
} as const satisfies Record<string, TweenPreset>;

export type TweenName = keyof typeof tweens;

/** A spring that reaches its target on the first frame: no travel, no overshoot. */
export const REDUCED_SPRING: SpringPreset = { stiffness: 1, damping: 1 };

/** Whether the user asked for reduced motion (reactive inside effects and templates). */
export function isReducedMotion(): boolean {
	return prefersReducedMotion.current;
}

/** Options for `new Spring(value, springOptions('fastSpatial'))`. */
export function springOptions(name: SpringName, reduced = isReducedMotion()): SpringPreset {
	return reduced ? REDUCED_SPRING : springs[name];
}

/** Options for `new Tween(value, tweenOptions('effectsDefault'))`. */
export function tweenOptions(name: TweenName, reduced = isReducedMotion()): TweenPreset {
	const preset = tweens[name];
	if (!reduced) return preset;
	return {
		duration: Math.min(preset.duration, REDUCED_MOTION_MAX_MS),
		easing: easings.effects
	};
}

export interface MotionParams {
	delay?: number;
	duration?: number;
	easing?: Easing;
	x?: number | string;
	y?: number | string;
	start?: number;
}

/**
 * Parameters for `svelte/transition` (`fly`, `scale`, `fade`). With reduced motion the
 * travel (`x`, `y`) and scale (`start`) are removed, the delay (stagger) is dropped and the
 * duration is capped at 200 ms, which leaves a plain fade.
 */
export function motionParams<P extends MotionParams>(params: P, reduced = isReducedMotion()): P {
	if (!reduced) return params;
	const out: MotionParams = {
		...params,
		delay: 0,
		duration: Math.min(params.duration ?? REDUCED_MOTION_MAX_MS, REDUCED_MOTION_MAX_MS),
		easing: easings.effects
	};
	if (params.x !== undefined) out.x = 0;
	if (params.y !== undefined) out.y = 0;
	if (params.start !== undefined) out.start = 1;
	return out as P;
}
