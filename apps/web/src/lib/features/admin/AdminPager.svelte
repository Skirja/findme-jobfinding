<script lang="ts">
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';

	/** Previous/next paging of an admin table; hidden when there is one page. */
	let { page, total, onpage }: { page: number; total: number; onpage: (page: number) => void } =
		$props();
</script>

{#if total > 1}
	<nav class="flex items-center justify-between gap-2" aria-label={m.admin_pages()}>
		<Button variant="outline" size="sm" disabled={page <= 1} onclick={() => onpage(page - 1)}>
			{m.billing_prev()}
		</Button>
		<span class="text-sm text-muted-foreground">{m.billing_page({ page, total })}</span>
		<Button variant="outline" size="sm" disabled={page >= total} onclick={() => onpage(page + 1)}>
			{m.billing_next()}
		</Button>
	</nav>
{/if}
