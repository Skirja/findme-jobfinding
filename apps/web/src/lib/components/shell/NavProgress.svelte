<script lang="ts">
	import { navigating } from '$app/state';
	import { m } from '#lib/paraglide/messages.js';

	// Navigation progress (design doc §B.2 "Global"): a 4 px wavy indeterminate indicator under
	// the top bar. Fast navigations never show it: it appears once a navigation has lasted
	// 150 ms and leaves as soon as it ends. Under reduced motion it is a full bar that pulses its
	// opacity (ADR-0037 decision 10), so it never reads as a finished 100 %.
	const DELAY_MS = 150;

	const uid = $props.id();
	const patternId = `nav-progress-wave-${uid}`;

	const busy = $derived(navigating.to !== null);
	let shown = $state(false);

	$effect(() => {
		if (!busy) {
			shown = false;
			return;
		}
		const timer = setTimeout(() => (shown = true), DELAY_MS);
		return () => clearTimeout(timer);
	});
</script>

{#if shown}
	<div
		role="progressbar"
		aria-label={m.shell_loading_page()}
		class="pointer-events-none fixed inset-x-0 top-(--header-h) z-50 h-1 overflow-hidden bg-secondary-container"
	>
		<div class="segment motion-reduce:hidden">
			<svg class="wave text-primary" height="4" aria-hidden="true" focusable="false">
				<defs>
					<pattern id={patternId} width="24" height="4" patternUnits="userSpaceOnUse">
						<path
							d="M0 2 Q6 0.5 12 2 T24 2"
							fill="none"
							stroke="currentColor"
							stroke-width="1.5"
							stroke-linecap="round"
						/>
					</pattern>
				</defs>
				<rect width="100%" height="4" fill="url(#{patternId})" />
			</svg>
		</div>
		<div class="pulse hidden h-full w-full bg-primary motion-reduce:block"></div>
	</div>
{/if}

<style>
	.segment {
		position: absolute;
		inset-block: 0;
		left: 0;
		width: 40%;
		overflow: hidden;
		animation: nav-progress-travel 1600ms cubic-bezier(0.2, 0, 0, 1) infinite;
	}

	.wave {
		display: block;
		width: calc(100% + 24px);
		animation: nav-progress-wave 500ms linear infinite;
	}

	@keyframes nav-progress-travel {
		from {
			transform: translateX(-100%);
		}
		to {
			transform: translateX(250%);
		}
	}

	@keyframes nav-progress-wave {
		from {
			transform: translateX(0);
		}
		to {
			transform: translateX(-24px);
		}
	}

	@keyframes nav-progress-pulse {
		from {
			opacity: 1;
		}
		to {
			opacity: 0.35;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.segment,
		.wave {
			animation: none;
		}
		.pulse {
			animation: nav-progress-pulse 1000ms ease-in-out infinite alternate;
		}
	}
</style>
