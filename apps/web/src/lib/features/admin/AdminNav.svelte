<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	/** The sections of the admin panel (S17, S18, S20); scrolls sideways on a narrow screen. */
	const links: { path: string; label: () => string }[] = [
		{ path: '/admin/dashboard', label: m.admin_nav_dashboard },
		{ path: '/admin/users', label: m.admin_nav_users },
		{ path: '/admin/organizations', label: m.admin_nav_organizations },
		{ path: '/admin/jobs', label: m.admin_nav_jobs },
		{ path: '/admin/reports', label: m.admin_nav_reports },
		{ path: '/admin/reviews', label: m.admin_nav_reviews },
		{ path: '/admin/analytics', label: m.admin_nav_analytics },
		{ path: '/admin/billing', label: m.admin_nav_billing },
		{ path: '/admin/cms', label: m.admin_nav_cms },
		{ path: '/admin/logs', label: m.admin_nav_logs }
	];

	function current(path: string): boolean {
		const here = page.url.pathname;
		const base: string = localized(path);
		return here === base || here.startsWith(`${base}/`);
	}
</script>

<nav aria-label={m.admin_nav_label()} class="-mx-4 overflow-x-auto px-4">
	<ul class="flex min-w-max gap-1 border-b">
		{#each links as l (l.path)}
			{@const active = current(l.path)}
			<li>
				<a
					href={resolve(localized(l.path))}
					aria-current={active ? 'page' : undefined}
					class={[
						'-mb-px inline-flex h-10 items-center border-b-2 px-3 text-sm font-medium whitespace-nowrap',
						active
							? 'border-primary text-foreground'
							: 'border-transparent text-muted-foreground hover:text-foreground'
					]}
				>
					{l.label()}
				</a>
			</li>
		{/each}
	</ul>
</nav>
