<script lang="ts">
	import { resolve } from '$app/paths';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	/** Switches between the saved jobs and the saved searches of a seeker. */
	let { current }: { current: 'jobs' | 'searches' } = $props();

	const tabs = [
		{ id: 'jobs', path: '/seeker/saved', label: m.saved_nav_jobs },
		{ id: 'searches', path: '/seeker/saved/searches', label: m.saved_nav_searches }
	] as const;
</script>

<nav class="flex gap-1 border-b" aria-label={m.saved_nav_label()}>
	{#each tabs as t (t.id)}
		<a
			href={resolve(localized(t.path))}
			aria-current={current === t.id ? 'page' : undefined}
			class={[
				'-mb-px border-b-2 px-3 py-2 text-sm font-medium',
				current === t.id
					? 'border-primary text-foreground'
					: 'border-transparent text-muted-foreground hover:text-foreground'
			]}
		>
			{t.label()}
		</a>
	{/each}
</nav>
