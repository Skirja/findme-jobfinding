<script lang="ts">
	import BuildingIcon from '@lucide/svelte/icons/building-2';

	/**
	 * An organization logo, or a building icon when there is none (or it fails to load). Where
	 * the organization's name is shown beside it, pass `decorative`: the image then has an empty
	 * alt, so the name is read once (audit public-22).
	 */
	let {
		url,
		name,
		size = 'md',
		decorative = false
	}: { url: string | null; name: string; size?: 'md' | 'lg'; decorative?: boolean } = $props();
	// The URL that failed to load; a refreshed presigned URL gets a new chance.
	let failedUrl = $state<string | null>(null);
	const failed = $derived(url !== null && failedUrl === url);
</script>

<div
	class={[
		'flex shrink-0 items-center justify-center overflow-hidden rounded-xl border bg-muted',
		size === 'lg' ? 'size-16' : 'size-12'
	]}
>
	{#if url && !failed}
		<img
			src={url}
			alt={decorative ? '' : name}
			class="size-full object-contain"
			onerror={() => (failedUrl = url)}
		/>
	{:else}
		<BuildingIcon class="size-6 text-muted-foreground" aria-hidden="true" />
	{/if}
</div>
