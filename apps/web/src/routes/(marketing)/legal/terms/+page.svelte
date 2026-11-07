<script lang="ts">
	import LegalPage from '#lib/components/marketing/LegalPage.svelte';
	import { m } from '#lib/paraglide/messages.js';
</script>

<LegalPage
	title={m.terms_title()}
	metaTitle={m.terms_meta_title()}
	metaDescription={m.terms_meta_description()}
	path="/legal/terms"
	intro={m.terms_intro()}
	updated="2026-11-07"
	sections={[
		{ title: m.terms_eligibility_title, body: m.terms_eligibility_body },
		{ title: m.terms_account_title, body: m.terms_account_body },
		{ title: m.terms_conduct_title, body: m.terms_conduct_body },
		{ title: m.terms_content_title, body: m.terms_content_body },
		{ title: m.terms_paid_title, body: m.terms_paid_body },
		{ title: m.terms_moderation_title, body: m.terms_moderation_body },
		{ title: m.terms_liability_title, body: m.terms_liability_body },
		{ title: m.terms_law_title, body: m.terms_law_body }
	]}
/>
