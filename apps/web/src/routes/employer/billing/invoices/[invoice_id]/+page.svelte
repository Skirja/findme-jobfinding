<script lang="ts">
	import { page } from '$app/state';
	import InvoiceView from '#lib/features/billing/InvoiceView.svelte';
</script>

{#key page.params.invoice_id}
	<InvoiceView invoiceId={page.params.invoice_id ?? ''} />
{/key}
