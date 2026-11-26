<script lang="ts">
	import MailCheckIcon from '@lucide/svelte/icons/mail-check';
	import { resolve } from '$app/paths';
	import { onDestroy } from 'svelte';
	import { isApiError } from '#lib/api/errors.js';
	import Illustration, {
		type Glyph,
		type Piece
	} from '#lib/components/illustrations/Illustration.svelte';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import type { LocalizedPath } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import FormAlert from './FormAlert.svelte';
	import { maskEmail } from './check-email';
	import { authErrorMessage } from './errors';

	/**
	 * The "check your email" step after registering (auth-comms-04, design doc §B.15). The new
	 * account is already signed in, so the main action continues to `continueHref` (the `next`
	 * page or the role's area); verifying can happen later. Resending waits `cooldownSeconds`, or
	 * as long as the server's `Retry-After` asks.
	 */
	let {
		email,
		continueHref,
		resend,
		cooldownSeconds = 60
	}: {
		email: string;
		continueHref: LocalizedPath;
		resend: () => Promise<void>;
		cooldownSeconds?: number;
	} = $props();

	const pieces: Piece[] = [
		{ shape: 'Cookie9Sided', x: 36, y: 10, size: 92, tone: 'primary' },
		{ shape: 'Sunny', x: 118, y: 14, size: 26, tone: 'tertiary' },
		{ shape: 'Pill', x: 14, y: 78, size: 24, tone: 'secondary' }
	];
	const glyph: Glyph = { icon: MailCheckIcon, x: 62, y: 36, size: 40, tone: 'primary' };

	let sending = $state(false);
	let resent = $state(false);
	let error = $state<string | null>(null);
	let until = $state(0);
	let now = $state(Date.now());
	const remaining = $derived(Math.max(0, Math.ceil((until - now) / 1000)));

	let timer: ReturnType<typeof setInterval> | undefined;

	/** Counts down from an event handler, so no effect writes state; the timer stops at zero. */
	function startCooldown(seconds: number) {
		clearInterval(timer);
		now = Date.now();
		until = now + seconds * 1000;
		timer = setInterval(() => {
			now = Date.now();
			if (now >= until) clearInterval(timer);
		}, 1000);
	}

	onDestroy(() => clearInterval(timer));

	async function onResend() {
		sending = true;
		resent = false;
		error = null;
		try {
			await resend();
			resent = true;
			startCooldown(cooldownSeconds);
		} catch (err) {
			error = authErrorMessage(err);
			if (isApiError(err) && err.retryAfter) startCooldown(err.retryAfter);
		} finally {
			sending = false;
		}
	}
</script>

<div class="flex flex-col gap-5">
	<Illustration {pieces} {glyph} class="mx-auto h-28 w-auto" />
	<div class="flex flex-col gap-1">
		<p class="text-body-md text-on-surface-variant">{m.auth_check_email_sent_to()}</p>
		<p class="text-title-md break-all text-on-surface">{maskEmail(email)}</p>
	</div>
	<p class="text-body-md">{m.auth_check_email_body()}</p>
	<p class="text-body-sm text-on-surface-variant">{m.auth_check_email_signed_in()}</p>
	<a href={resolve(continueHref)} class={buttonVariants({ class: 'w-full' })}>
		{m.auth_check_email_continue()}
	</a>

	<div class="flex flex-col gap-3 border-t border-border pt-5">
		<p class="text-body-sm text-on-surface-variant">{m.auth_check_email_hint()}</p>
		<Button variant="outline" disabled={sending || remaining > 0} onclick={onResend}>
			{#if sending}
				{m.auth_submitting()}
			{:else if remaining > 0}
				{m.auth_check_email_resend_in({ seconds: remaining })}
			{:else}
				{m.auth_check_email_resend()}
			{/if}
		</Button>
		<p role="status" class="min-h-5 text-body-sm text-success">
			{resent ? m.auth_check_email_resent() : ''}
		</p>
		<FormAlert message={error} />
	</div>
</div>
