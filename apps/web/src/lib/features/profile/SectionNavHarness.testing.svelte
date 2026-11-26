<script lang="ts">
	import ProfileSectionNav from './ProfileSectionNav.svelte';

	/* Test-only page for TC-UX-408: the section navigation beside tall sections with a field each. */
	let { sections }: { sections: { id: string; label: string }[] } = $props();
</script>

<!-- Stands in for the app's sticky top bar, which the navigation sticks under. -->
<div class="h-(--header-h)"></div>
<div class="lg:grid lg:grid-cols-[14rem_minmax(0,1fr)] lg:gap-8">
	<ProfileSectionNav {sections} completeness={40} />
	<div class="flex flex-col gap-6">
		{#each sections as s (s.id)}
			<section id={s.id} class="h-[900px] border">
				<h2>{s.label}</h2>
				{#each [1, 2, 3, 4] as n (n)}
					<label class="mt-4 block">Isian {n} <input data-testid="field-{s.id}-{n}" /></label>
				{/each}
			</section>
		{/each}
	</div>
</div>
