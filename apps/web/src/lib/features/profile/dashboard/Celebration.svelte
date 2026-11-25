<script lang="ts">
	import type { Attachment } from 'svelte/attachments';
	import { prefersReducedMotion } from 'svelte/motion';
	import { ShapeIcon, ShapeMorph } from '#lib/components/shape/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import type { ShapeName } from '#lib/design/shapes/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import type { Crossing } from './celebration';
	import { tierLabel } from './labels';

	/**
	 * The tier celebration (UI-27, ADR-0038 rule 4, design doc §B.6): a Circle that morphs into a
	 * SoftBurst, a short burst of CSS-only mini shapes and a polite announcement. The live region
	 * is always in the DOM, and its text is written a moment after the crossing, so it is announced
	 * even when the dashboard mounts with the crossing (back from the profile editor): text added in
	 * the same task as its live region is not read out. Under reduced motion the shape does not
	 * morph (ShapeMorph jumps) and no particle is drawn; the text stays.
	 */
	let { crossing, onclose }: { crossing: Crossing | null; onclose: () => void } = $props();

	const headingId = $props.id();

	// 20 particles of 780 ms with up to 80 ms stagger: within the 16–24 and 900 ms of §B.6.
	const PARTICLE_COUNT = 20;
	const PARTICLE_SHAPES: ShapeName[] = [
		'Sunny',
		'Cookie4Sided',
		'Circle',
		'SoftBurst',
		'Clover4Leaf'
	];
	const PARTICLE_TONES = ['text-primary', 'text-tertiary', 'text-secondary'];

	const particles = Array.from({ length: PARTICLE_COUNT }, (_, i) => {
		const angle = (i / PARTICLE_COUNT) * 2 * Math.PI;
		const distance = i % 2 === 0 ? 56 : 80;
		return {
			shape: PARTICLE_SHAPES[i % PARTICLE_SHAPES.length],
			tone: PARTICLE_TONES[i % PARTICLE_TONES.length],
			size: i % 3 === 0 ? 12 : 8,
			dx: `${Math.round(Math.cos(angle) * distance)}px`,
			dy: `${Math.round(Math.sin(angle) * distance)}px`,
			rotate: `${(i % 4) * 90 + 45}deg`,
			delay: `${(i % 5) * 20}ms`
		};
	});

	// The crossing whose shape has morphed and whose particles have finished; a new crossing
	// starts again from a Circle with a fresh burst.
	let morphed = $state.raw<Crossing | null>(null);
	let settled = $state.raw<Crossing | null>(null);
	const showParticles = $derived(
		crossing !== null && settled !== crossing && !prefersReducedMotion.current
	);

	/** Morphs the shape on the frame after it was drawn as a Circle. */
	function morphOnNextFrame() {
		const current = crossing;
		const frame = requestAnimationFrame(() => (morphed = current));
		return () => cancelAnimationFrame(frame);
	}

	/** Removes the particles once the last one has finished, so none stays in the DOM. */
	function endBurst() {
		settled = crossing;
	}

	const title = $derived(
		crossing ? m.seeker_dash_celebrate_title({ tier: tierLabel(crossing.to) }) : ''
	);
	const body = $derived(crossing ? m.seeker_dash_celebrate_body({ value: crossing.value }) : '');

	/** How long the live region exists before the announcement is written into it. */
	const ANNOUNCE_DELAY_MS = 150;
	const announcement = $derived(crossing ? `${title} ${body}` : '');

	/** Empties the live region, then writes `text` into it once it is in the accessibility tree. */
	function announce(text: string): Attachment<HTMLElement> {
		return (region) => {
			region.textContent = '';
			if (!text) return;
			const timer = setTimeout(() => (region.textContent = text), ANNOUNCE_DELAY_MS);
			return () => clearTimeout(timer);
		};
	}
</script>

<div
	role="status"
	aria-live="polite"
	aria-atomic="true"
	class="sr-only"
	{@attach announce(announcement)}
></div>

{#if crossing}
	<section
		aria-labelledby={headingId}
		data-testid="celebration"
		class="relative flex flex-wrap items-center gap-4 overflow-hidden rounded-shape-xl bg-tertiary-container p-5 text-on-tertiary-container"
	>
		<div
			class="relative grid size-16 shrink-0 place-items-center"
			aria-hidden="true"
			{@attach morphOnNextFrame}
		>
			<ShapeMorph
				shape={morphed === crossing ? 'SoftBurst' : 'Circle'}
				size={56}
				class="text-tertiary"
			/>
			{#if showParticles}
				{#each particles as p, i (i)}
					<span
						data-celebration-particle
						class="particle absolute top-1/2 left-1/2 {p.tone}"
						style:--dx={p.dx}
						style:--dy={p.dy}
						style:--rot={p.rotate}
						style:animation-delay={p.delay}
						onanimationend={i === PARTICLE_COUNT - 1 ? endBurst : undefined}
					>
						<ShapeIcon shape={p.shape} size={p.size} />
					</span>
				{/each}
			{/if}
		</div>
		<div class="flex min-w-0 flex-1 flex-col gap-1">
			<h2 id={headingId} class="text-title-lg text-balance">{title}</h2>
			<p class="text-body-md">{body}</p>
		</div>
		<Button variant="outline" onclick={onclose}>{m.seeker_dash_celebrate_close()}</Button>
	</section>
{/if}

<style>
	.particle {
		opacity: 0;
		transform: translate(-50%, -50%);
	}

	@media (prefers-reduced-motion: no-preference) {
		.particle {
			animation: burst 780ms var(--ease-emph-decel) forwards;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.particle {
			display: none;
		}
	}

	@keyframes burst {
		0% {
			opacity: 1;
			transform: translate(-50%, -50%) scale(0.4) rotate(0deg);
		}
		70% {
			opacity: 1;
		}
		100% {
			opacity: 0;
			transform: translate(calc(-50% + var(--dx)), calc(-50% + var(--dy))) scale(1)
				rotate(var(--rot));
		}
	}
</style>
