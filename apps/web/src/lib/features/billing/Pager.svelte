<script lang="ts">
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';

	/** Previous/next paging of a billing list; hidden when there is one page. */
	let { page = $bindable(), total }: { page: number; total: number } = $props();
</script>

{#if total > 1}
	<div class="flex items-center justify-between gap-2">
		<Button variant="outline" size="sm" disabled={page <= 1} onclick={() => (page -= 1)}>
			{m.billing_prev()}
		</Button>
		<span class="text-sm text-muted-foreground">{m.billing_page({ page, total })}</span>
		<Button variant="outline" size="sm" disabled={page >= total} onclick={() => (page += 1)}>
			{m.billing_next()}
		</Button>
	</div>
{/if}
