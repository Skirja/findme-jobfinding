<script lang="ts">
	import { page } from '$app/state';
	import InvoiceView from '#lib/features/billing/InvoiceView.svelte';

	// The provider returns the browser here after checkout (API §8.3).
	const invoiceId = $derived(page.url.searchParams.get('invoice_id') ?? '');
</script>

{#key invoiceId}
	<InvoiceView {invoiceId} result />
{/key}
