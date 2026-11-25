import { describe, expect, it } from 'vitest';
import {
	REDUCED_MOTION_MAX_MS,
	cubicBezier,
	durations,
	easings,
	linearEasing,
	motionParams,
	springOptions,
	springs,
	tweenOptions,
	tweens,
	type Easing
} from './motion';
import {
	blocks,
	declarations,
	parseCubicBezier,
	parseLinear,
	readLayoutCss,
	simulateSpring,
	themeTokens,
	toMs,
	topLevel
} from './css-tokens.testing';

// TC-UX-103 (U1, UI-19, §A.6): motion presets exist with valid values, the Svelte springs
// follow the CSS spring curves, JS and CSS tokens agree, and every reduced-motion fallback is
// at most 200 ms without overshoot.

const css = readLayoutCss();
const root = topLevel(css, ':root');
const theme = themeTokens(css);

const SPRING_NAMES = ['fastSpatial', 'defaultSpatial', 'slowSpatial', 'standard'] as const;
const TWEEN_NAMES = ['effectsFast', 'effectsDefault', 'effectsSlow'] as const;
const EASE_TOKENS = [
	'standard',
	'standard-decel',
	'standard-accel',
	'emphasized',
	'emph-decel',
	'emph-accel',
	'spring-fast',
	'spring',
	'effects'
] as const;
const DURATION_TOKENS: Record<string, number> = {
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
	'spring-fast': 360,
	'spring-default': 435,
	'spring-slow': 600,
	'effects-fast': 150,
	'effects-default': 231,
	'effects-slow': 326
};

const FRAME_MS = 1000 / 60;
const samples = (n = 200) => Array.from({ length: n + 1 }, (_, i) => i / n);

function cssEasing(token: string): Easing {
	const raw = theme.get(`--ease-${token}`);
	if (!raw) throw new Error(`--ease-${token} is not defined in @theme`);
	return raw.startsWith('linear(')
		? linearEasing(parseLinear(raw))
		: cubicBezier(...parseCubicBezier(raw));
}

function noOvershoot(easing: Easing) {
	const values = samples().map(easing);
	expect(values[0]).toBeCloseTo(0, 6);
	expect(values.at(-1)).toBeCloseTo(1, 6);
	for (let i = 1; i < values.length; i++) {
		expect(values[i]).toBeGreaterThanOrEqual(values[i - 1] - 1e-9);
		expect(values[i]).toBeLessThanOrEqual(1 + 1e-9);
	}
}

describe('TC-UX-103 motion presets (#lib/design/motion)', () => {
	it('TC-UX-103 exports the four spring presets with stiffness and damping in (0, 1]', () => {
		expect(Object.keys(springs).sort()).toEqual([...SPRING_NAMES].sort());
		for (const name of SPRING_NAMES) {
			const { stiffness, damping } = springs[name];
			expect(stiffness, name).toBeGreaterThan(0);
			expect(stiffness, name).toBeLessThanOrEqual(1);
			expect(damping, name).toBeGreaterThan(0);
			expect(damping, name).toBeLessThanOrEqual(1);
		}
	});

	it('TC-UX-103 spatial springs follow their CSS linear() curve over the token duration', () => {
		const pairs = [
			['fastSpatial', 'spring-fast', 'spring-fast'],
			['defaultSpatial', 'spring', 'spring-default'],
			['slowSpatial', 'spring', 'spring-slow']
		] as const;
		for (const [preset, ease, dur] of pairs) {
			const durationMs = toMs(root.get(`--dur-${dur}`) ?? '');
			const frames = Math.round(durationMs / FRAME_MS);
			const curve = cssEasing(ease);
			const sim = simulateSpring(springs[preset], frames);
			const rms = Math.sqrt(
				sim.reduce((sum, v, i) => sum + (v - curve(i / frames)) ** 2, 0) / sim.length
			);
			expect(rms, `${preset} vs --ease-${ease}`).toBeLessThan(0.03);
			// Settled (within 1%) by the end of the token duration.
			expect(Math.abs(1 - sim[frames]), preset).toBeLessThan(0.01);
		}
	});

	it('TC-UX-103 the standard spring settles without visible overshoot', () => {
		const sim = simulateSpring(springs.standard, 60);
		expect(Math.max(...sim)).toBeLessThan(1.02);
		expect(sim.at(-1)).toBe(1);
	});

	it('TC-UX-103 effects tweens are 150/231/326 ms with a non-overshooting easing', () => {
		expect(Object.keys(tweens).sort()).toEqual([...TWEEN_NAMES].sort());
		expect(tweens.effectsFast.duration).toBe(150);
		expect(tweens.effectsDefault.duration).toBe(231);
		expect(tweens.effectsSlow.duration).toBe(326);
		for (const name of TWEEN_NAMES) noOvershoot(tweens[name].easing);
	});

	it('TC-UX-103 JS easings and durations equal the CSS tokens of layout.css', () => {
		const jsByToken: Record<(typeof EASE_TOKENS)[number], Easing> = {
			standard: easings.standard,
			'standard-decel': easings.standardDecel,
			'standard-accel': easings.standardAccel,
			emphasized: easings.emphasized,
			'emph-decel': easings.emphDecel,
			'emph-accel': easings.emphAccel,
			'spring-fast': easings.springFast,
			spring: easings.spring,
			effects: easings.effects
		};
		for (const token of EASE_TOKENS) {
			const fromCss = cssEasing(token);
			for (const t of samples(50)) {
				expect(jsByToken[token](t), `${token} @ ${t}`).toBeCloseTo(fromCss(t), 3);
			}
		}
		for (const [token, ms] of Object.entries(DURATION_TOKENS)) {
			expect(toMs(root.get(`--dur-${token}`) ?? 'missing'), `--dur-${token}`).toBe(ms);
		}
		const jsDurations = Object.values(durations).sort((a, b) => a - b);
		expect(jsDurations).toEqual(Object.values(DURATION_TOKENS).sort((a, b) => a - b));
	});

	it('TC-UX-103 linearEasing follows CSS linear() stop semantics', () => {
		const e = linearEasing([
			[0, null],
			[0.5, 0.25],
			[1, null]
		]);
		expect(e(0)).toBe(0);
		expect(e(0.125)).toBeCloseTo(0.25, 6);
		expect(e(0.25)).toBeCloseTo(0.5, 6);
		expect(e(0.625)).toBeCloseTo(0.75, 6);
		expect(e(1)).toBe(1);
		expect(cubicBezier(0, 0, 1, 1)(0.3)).toBeCloseTo(0.3, 4);
	});

	it('TC-UX-103 standard, decelerate and accelerate easings do not overshoot', () => {
		for (const e of [
			easings.standard,
			easings.standardDecel,
			easings.standardAccel,
			easings.emphasized,
			easings.emphDecel,
			easings.emphAccel,
			easings.effects
		]) {
			noOvershoot(e);
		}
	});
});

describe('TC-UX-103 reduced-motion fallback', () => {
	it('TC-UX-103 reduced springs settle within 200 ms without overshoot', () => {
		for (const name of SPRING_NAMES) {
			const sim = simulateSpring(springOptions(name, true), 60);
			const settledAt = sim.findIndex((v) => v === 1);
			expect(Math.max(...sim), name).toBeLessThanOrEqual(1);
			expect(settledAt, name).toBeGreaterThanOrEqual(0);
			expect(settledAt * FRAME_MS, name).toBeLessThanOrEqual(REDUCED_MOTION_MAX_MS);
		}
		expect(REDUCED_MOTION_MAX_MS).toBeLessThanOrEqual(200);
	});

	it('TC-UX-103 without reduced motion the presets are returned unchanged', () => {
		for (const name of SPRING_NAMES) expect(springOptions(name, false)).toEqual(springs[name]);
		for (const name of TWEEN_NAMES) expect(tweenOptions(name, false)).toEqual(tweens[name]);
	});

	it('TC-UX-103 reduced tweens last at most 200 ms with a non-overshooting easing', () => {
		for (const name of TWEEN_NAMES) {
			const t = tweenOptions(name, true);
			expect(t.duration, name).toBeLessThanOrEqual(200);
			noOvershoot(t.easing);
		}
	});

	it('TC-UX-103 motionParams turns spatial transitions into a short fade', () => {
		const spatial = {
			duration: 400,
			delay: 80,
			x: 30,
			y: -12,
			start: 0.92,
			easing: easings.springFast
		};
		const reduced = motionParams(spatial, true);
		expect(reduced.duration).toBeLessThanOrEqual(200);
		expect(reduced.delay).toBe(0);
		expect(reduced.x).toBe(0);
		expect(reduced.y).toBe(0);
		expect(reduced.start).toBe(1);
		noOvershoot(reduced.easing!);
		expect(motionParams(spatial, false)).toEqual(spatial);
		expect(motionParams({ duration: 120 }, true).duration).toBe(120);
	});

	it('TC-UX-103 layout.css clamps durations and drops spring overshoot under prefers-reduced-motion', () => {
		const reducedRoot = new Map<string, string>();
		for (const b of blocks(css)) {
			if (
				b.prelude === ':root' &&
				b.parents.some((p) => /prefers-reduced-motion:\s*reduce/.test(p))
			) {
				for (const [k, v] of declarations(b.body)) reducedRoot.set(k, v);
			}
		}
		const effective = new Map([...root, ...reducedRoot]);
		for (const token of Object.keys(DURATION_TOKENS)) {
			expect(toMs(effective.get(`--dur-${token}`) ?? 'missing'), token).toBeLessThanOrEqual(200);
		}
		for (const token of ['spring-fast', 'spring', 'emphasized']) {
			const value = reducedRoot.get(`--ease-${token}`);
			expect(value, `--ease-${token}`).toBeDefined();
			const resolved = value!.startsWith('var(') ? theme.get('--ease-effects')! : value!;
			noOvershoot(
				resolved.startsWith('linear(')
					? linearEasing(parseLinear(resolved))
					: cubicBezier(...parseCubicBezier(resolved))
			);
		}
	});
});
