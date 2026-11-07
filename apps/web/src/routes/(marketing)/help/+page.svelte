<script lang="ts">
	import Meta from '#lib/components/seo/Meta.svelte';
	import { m } from '#lib/paraglide/messages.js';

	const faqs = [
		{ q: m.help_q_cost, a: m.help_a_cost },
		{ q: m.help_q_age, a: m.help_a_age },
		{ q: m.help_q_roles, a: m.help_a_roles },
		{ q: m.help_q_status, a: m.help_a_status },
		{ q: m.help_q_ai, a: m.help_a_ai },
		{ q: m.help_q_verified, a: m.help_a_verified },
		{ q: m.help_q_payment, a: m.help_a_payment },
		{ q: m.help_q_delete, a: m.help_a_delete }
	];
</script>

<Meta title={m.help_meta_title()} description={m.help_meta_description()} path="/help" />

<div class="mx-auto flex max-w-3xl flex-col gap-6">
	<h1 class="text-4xl font-extrabold tracking-tight">{m.help_title()}</h1>
	<div class="flex flex-col divide-y rounded-xl border">
		{#each faqs as faq (faq.q)}
			<details class="group p-5">
				<summary class="cursor-pointer list-none font-semibold marker:hidden">
					<h2 class="inline">{faq.q()}</h2>
				</summary>
				<p class="mt-3 text-muted-foreground">{faq.a()}</p>
			</details>
		{/each}
	</div>
</div>
