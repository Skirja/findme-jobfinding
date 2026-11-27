<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	/** The parts of billing administration (FR-717..FR-719). */
	const links: { path: string; label: () => string }[] = [
		{ path: '/admin/billing', label: m.admin_billing_nav_subscriptions },
		{ path: '/admin/billing/transactions', label: m.admin_billing_nav_transactions },
		{ path: '/admin/billing/plans', label: m.admin_billing_nav_plans }
	];
</script>

<nav aria-label={m.admin_billing_nav_label()}>
	<ul class="flex flex-wrap gap-2">
		{#each links as l (l.path)}
			{@const active = page.url.pathname === localized(l.path)}
			<li>
				<a
					href={resolve(localized(l.path))}
					aria-current={active ? 'page' : undefined}
					class={[
						'state-layer inline-flex h-10 items-center rounded-shape-full border px-4 text-label-lg max-sm:min-h-11',
						active
							? 'border-transparent bg-secondary-container text-on-secondary-container'
							: 'border-outline text-on-surface-variant'
					]}
				>
					{l.label()}
				</a>
			</li>
		{/each}
	</ul>
</nav>
