<script lang="ts">
	import LinkIcon from '@lucide/svelte/icons/link';
	import { resolve } from '$app/paths';
	import { toast } from 'svelte-sonner';
	import Meta from '#lib/components/seo/Meta.svelte';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	// Every question has a stable anchor (public-19), listed at the top and shareable with a
	// copy-link button. The questions are the page's only h2 headings; the list of questions and
	// the related links are labelled navigation landmarks. The contact channels stay hidden until the owner provides real ones
	// (owner decision F.4).
	const faqs = [
		{ id: 'biaya', q: m.help_q_cost, a: m.help_a_cost },
		{ id: 'usia', q: m.help_q_age, a: m.help_a_age },
		{ id: 'jenis-akun', q: m.help_q_roles, a: m.help_a_roles },
		{ id: 'status-lamaran', q: m.help_q_status, a: m.help_a_status },
		{ id: 'fitur-ai', q: m.help_q_ai, a: m.help_a_ai },
		{ id: 'terverifikasi', q: m.help_q_verified, a: m.help_a_verified },
		{ id: 'pembayaran', q: m.help_q_payment, a: m.help_a_payment },
		{ id: 'hapus-akun', q: m.help_q_delete, a: m.help_a_delete }
	];

	const more = [
		{ href: '/pricing', label: m.help_more_pricing },
		{ href: '/blog', label: m.help_more_blog },
		{ href: '/legal/terms', label: m.help_more_terms },
		{ href: '/legal/privacy', label: m.help_more_privacy }
	];

	async function copyLink(id: string) {
		const url = new URL(location.href);
		url.hash = id;
		try {
			await navigator.clipboard.writeText(url.href);
			toast.success(m.help_link_copied());
		} catch {
			toast.error(m.help_copy_failed());
		}
	}
</script>

<Meta title={m.help_meta_title()} description={m.help_meta_description()} path="/help" />

<div class="mx-auto flex max-w-3xl flex-col gap-8">
	<header class="flex flex-col gap-3">
		<h1 class="text-display-sm text-pretty text-on-surface">{m.help_title()}</h1>
		<p class="text-body-lg text-on-surface-variant">{m.help_lead()}</p>
	</header>

	<nav aria-labelledby="help-contents" class="rounded-shape-lg bg-surface-container-low p-4">
		<p id="help-contents" class="pb-2 text-title-md text-on-surface">{m.help_contents()}</p>
		<ul class="flex flex-col">
			{#each faqs as faq (faq.id)}
				<li>
					<a
						href="#{faq.id}"
						class="flex min-h-11 items-center rounded-shape-sm px-2 py-2 text-body-md text-primary underline-offset-4 hover:underline"
					>
						{faq.q()}
					</a>
				</li>
			{/each}
		</ul>
	</nav>

	<div
		class="flex flex-col divide-y divide-outline-variant rounded-shape-lg border border-outline-variant"
	>
		{#each faqs as faq (faq.id)}
			<section
				id={faq.id}
				class="flex scroll-mt-24 flex-col gap-2 p-5 target:bg-secondary-container/40"
				aria-labelledby="{faq.id}-q"
				data-testid="help-faq"
			>
				<div class="flex items-start justify-between gap-2">
					<h2 id="{faq.id}-q" class="pt-2 text-title-md text-on-surface">{faq.q()}</h2>
					<IconButton
						label={m.help_copy_link({ question: faq.q() })}
						onclick={() => copyLink(faq.id)}
					>
						<LinkIcon />
					</IconButton>
				</div>
				<p class="text-body-md text-on-surface-variant">{faq.a()}</p>
			</section>
		{/each}
	</div>

	<nav class="flex flex-col gap-3" aria-labelledby="help-more">
		<p id="help-more" class="text-title-md text-on-surface">{m.help_more_title()}</p>
		<ul class="flex flex-wrap gap-2">
			{#each more as link (link.href)}
				<li>
					<a
						href={resolve(localized(link.href))}
						class="inline-flex min-h-11 items-center rounded-shape-full border border-outline-variant px-4 text-label-lg text-on-surface hover:bg-surface-container"
					>
						{link.label()}
					</a>
				</li>
			{/each}
		</ul>
	</nav>
</div>
