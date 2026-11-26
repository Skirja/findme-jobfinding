<script lang="ts">
	import ArrowRightIcon from '@lucide/svelte/icons/arrow-right';
	import { resolve } from '$app/paths';
	import { ShapeIcon } from '#lib/components/shape/index.js';
	import type { ShapeName } from '#lib/design/shapes/index.js';
	import { localized, type LocalizedPath } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	/**
	 * Who FINDME is for (design §B.3, audit public-02, public-12): each card is one link to sign
	 * up with that role preselected (`/register?role=…`, the U3 funnel contract).
	 */
	type Audience = {
		role: 'seeker' | 'employer' | 'campus';
		title: () => string;
		body: () => string;
		cta: () => string;
		shape: ShapeName;
		tone: string;
	};

	const audiences: Audience[] = [
		{
			role: 'seeker',
			title: m.home_audience_seeker_title,
			body: m.home_audience_seeker_body,
			cta: m.home_audience_seeker_cta,
			shape: 'Circle',
			tone: 'bg-primary-container text-on-primary-container'
		},
		{
			role: 'employer',
			title: m.home_audience_employer_title,
			body: m.home_audience_employer_body,
			cta: m.home_audience_employer_cta,
			shape: 'Clover4Leaf',
			tone: 'bg-secondary-container text-on-secondary-container'
		},
		{
			role: 'campus',
			title: m.home_audience_campus_title,
			body: m.home_audience_campus_body,
			cta: m.home_audience_campus_cta,
			shape: 'Pentagon',
			tone: 'bg-tertiary-container text-on-tertiary-container'
		}
	];

	const register = localized('/register');
</script>

<section aria-labelledby="home-audiences" class="flex flex-col gap-6">
	<h2 id="home-audiences" class="text-title-lg text-balance sm:text-headline-sm">
		{m.home_audience_title()}
	</h2>
	<ul class="grid gap-4 md:grid-cols-3">
		{#each audiences as audience (audience.role)}
			<li
				class={[
					'relative flex flex-col gap-3 rounded-shape-xl p-6 transition-[border-radius] duration-(--dur-spring-fast) ease-(--ease-spring-fast) hover:rounded-shape-2xl motion-reduce:transition-none',
					audience.tone
				]}
			>
				<ShapeIcon shape={audience.shape} size={40} class="opacity-80" />
				<h3 class="text-title-md">{audience.title()}</h3>
				<p class="text-body-md">{audience.body()}</p>
				<a
					href={resolve(`${register}?role=${audience.role}` as LocalizedPath)}
					class="mt-auto inline-flex min-h-11 items-center gap-2 self-start text-label-lg underline-offset-4 after:absolute after:inset-0 after:rounded-[inherit] hover:underline"
				>
					{audience.cta()}
					<ArrowRightIcon class="size-4" aria-hidden="true" />
				</a>
			</li>
		{/each}
	</ul>
</section>
