<script lang="ts">
	import type { PresenceStatus } from './types';
	import { presenceLabel } from './text';

	let { status, class: className = '' }: { status: PresenceStatus; class?: string } = $props();
</script>

<span
	class={[
		'inline-block size-3 rounded-full border-2 border-background',
		status === 'online' && 'bg-emerald-500',
		status === 'away' && 'bg-amber-400',
		status === 'offline' && 'bg-muted-foreground/50',
		className
	]}
	title={presenceLabel(status)}
	data-presence={status}
>
	<span class="sr-only">{presenceLabel(status)}</span>
</span>
