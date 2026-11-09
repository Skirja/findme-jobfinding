<script lang="ts">
	import { Progress } from '#lib/components/ui/progress/index.js';
	import { m } from '#lib/paraglide/messages.js';

	let { value }: { value: number } = $props();
</script>

<div class="flex flex-col gap-2" data-testid="completeness">
	<div class="flex items-baseline justify-between gap-2">
		<span class="text-sm font-medium">{m.profile_completeness_label()}</span>
		<span class="text-2xl font-bold tabular-nums">{value}%</span>
	</div>
	<Progress {value} max={100} aria-label={m.profile_completeness_label()} />
	{#if value < 100}
		<p class="text-xs text-muted-foreground">{m.profile_completeness_hint()}</p>
	{/if}
</div>
