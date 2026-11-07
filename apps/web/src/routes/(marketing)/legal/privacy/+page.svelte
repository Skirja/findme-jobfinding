<script lang="ts">
	import LegalPage from '#lib/components/marketing/LegalPage.svelte';
	import { m } from '#lib/paraglide/messages.js';
</script>

<LegalPage
	title={m.privacy_title()}
	metaTitle={m.privacy_meta_title()}
	metaDescription={m.privacy_meta_description()}
	path="/legal/privacy"
	intro={m.privacy_intro()}
	updated="2026-11-07"
	sections={[
		{ title: m.privacy_collect_title, body: m.privacy_collect_body },
		{ title: m.privacy_use_title, body: m.privacy_use_body },
		{ title: m.privacy_share_title, body: m.privacy_share_body },
		{ title: m.privacy_retention_title, body: m.privacy_retention_body },
		{ title: m.privacy_rights_title, body: m.privacy_rights_body },
		{ title: m.privacy_security_title, body: m.privacy_security_body },
		{ title: m.privacy_cookies_title, body: m.privacy_cookies_body }
	]}
/>
