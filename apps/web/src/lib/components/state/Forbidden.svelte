<script lang="ts">
	import ShieldXIcon from '@lucide/svelte/icons/shield-x';
	import { resolve } from '$app/paths';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
</script>

<div class="flex flex-col items-center gap-3 rounded-xl border px-6 py-12 text-center">
	<ShieldXIcon class="size-10 text-muted-foreground" aria-hidden="true" />
	<h1 class="text-xl font-semibold">{m.state_forbidden_title()}</h1>
	<p class="max-w-prose text-sm text-muted-foreground">{m.state_forbidden_body()}</p>
	<a href={resolve(localized('/'))} class={buttonVariants({ variant: 'outline' })}>
		{m.state_forbidden_home()}
	</a>
</div>
