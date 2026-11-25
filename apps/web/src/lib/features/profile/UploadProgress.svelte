<script lang="ts">
	import { Progress } from '#lib/components/ui/progress/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { announcedPercent } from './announce';

	/**
	 * Upload progress: the bar follows every tick, the polite live region only each quarter
	 * (seeker-19), so a screen reader hears 0, 25, 50, 75 and 100 % instead of every change.
	 */
	let { value, class: className }: { value: number; class?: string } = $props();

	const step = $derived(announcedPercent(value));
</script>

<div class={['flex flex-col gap-1', className]}>
	<Progress {value} max={100} aria-label={m.profile_uploading()} />
	<p class="sr-only" aria-live="polite">{m.profile_upload_progress({ percent: step })}</p>
</div>
