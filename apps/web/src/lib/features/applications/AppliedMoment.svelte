<script lang="ts">
	import { onMount } from 'svelte';
	import { prefersReducedMotion } from 'svelte/motion';
	import CheckIcon from '@lucide/svelte/icons/check';
	import { resolve } from '$app/paths';
	import { ShapeMorph } from '#lib/components/shape/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { localized, type LocalizedPath } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	/**
	 * The "application sent" moment (design doc §Z, the core conversion moment): inside the apply
	 * dialog after a successful apply or quick apply, a Circle morphs into a SoftBurst, the dialog
	 * title says the application was sent, and a short "what's next" summary links to the
	 * application. Focus moves to the title, so the outcome is read out first. Under reduced
	 * motion the shape is already a SoftBurst and the moment only fades in.
	 */
	let { jobTitle, applicationHref }: { jobTitle: string; applicationHref: LocalizedPath } =
		$props();

	const reduced = prefersReducedMotion.current;
	let heading = $state<HTMLElement | null>(null);
	let burst = $state(reduced);

	onMount(() => {
		burst = true;
		heading?.focus({ preventScroll: true });
	});
</script>

<div
	class={[
		'flex flex-col items-center gap-4 text-center',
		reduced
			? 'animate-in duration-(--dur-short4) fade-in'
			: 'animate-in duration-(--dur-spring-default) ease-spring zoom-in-95 fade-in'
	]}
	data-testid="applied-moment"
	data-motion={reduced ? 'fade' : 'morph'}
>
	<div class="relative flex size-24 items-center justify-center text-primary-container">
		<ShapeMorph shape={burst ? 'SoftBurst' : 'Circle'} size={96} />
		<CheckIcon
			class="absolute size-10 text-on-primary-container"
			strokeWidth={2.5}
			aria-hidden="true"
		/>
	</div>
	<div class="flex flex-col gap-2">
		<Dialog.Title bind:ref={heading} tabindex={-1} class="outline-none focus-visible:outline-2">
			{m.apps_sent_title()}
		</Dialog.Title>
		<Dialog.Description class="text-body-md text-on-surface-variant">
			{m.apps_sent_body({ title: jobTitle })}
		</Dialog.Description>
	</div>
	<section
		class="flex w-full flex-col gap-2 rounded-shape-lg bg-surface-container p-4 text-left"
		aria-labelledby="applied-moment-next"
	>
		<h3 id="applied-moment-next" class="text-title-sm text-on-surface">{m.apps_next_title()}</h3>
		<ol class="flex list-decimal flex-col gap-1 pl-5 text-body-md text-on-surface-variant">
			<li>{m.apps_sent_next_review()}</li>
			<li>{m.apps_sent_next_updates()}</li>
			<li>{m.apps_sent_next_track()}</li>
		</ol>
	</section>
	<div class="flex w-full flex-col gap-2 sm:flex-row sm:justify-center">
		<a
			href={resolve(applicationHref)}
			class={buttonVariants({ class: 'max-sm:min-h-11' })}
			data-testid="applied-moment-link"
		>
			{m.apps_applied_view()}
		</a>
		<a
			href={resolve(localized('/jobs'))}
			class={buttonVariants({ variant: 'outline', class: 'max-sm:min-h-11' })}
		>
			{m.apps_find_jobs()}
		</a>
	</div>
</div>
