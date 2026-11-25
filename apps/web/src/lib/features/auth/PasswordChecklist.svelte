<script lang="ts">
	import CheckIcon from '@lucide/svelte/icons/check';
	import CircleIcon from '@lucide/svelte/icons/circle';
	import { m } from '#lib/paraglide/messages.js';
	import { passwordChecks, type PasswordRuleId } from './password';

	/**
	 * The live FR-102 checklist under a new password (auth-comms-05). It is not a live region:
	 * it sits in the field's description, so it is read with the field, and every rule carries
	 * its state in words as well as an icon.
	 */
	let { password }: { password: string } = $props();

	const labels: Record<PasswordRuleId, () => string> = {
		length: m.auth_pw_rule_length,
		upper: m.auth_pw_rule_upper,
		digit: m.auth_pw_rule_digit,
		symbol: m.auth_pw_rule_symbol
	};

	const checks = $derived(passwordChecks(password));
</script>

<ul class="grid gap-x-4 gap-y-1 text-body-sm sm:grid-cols-2">
	{#each checks as check (check.id)}
		<li
			data-rule={check.id}
			data-met={String(check.met)}
			class={[
				'flex items-center gap-2 transition-colors duration-(--dur-effects-fast) ease-effects',
				check.met ? 'text-on-surface' : 'text-on-surface-variant'
			]}
		>
			{#if check.met}
				<CheckIcon class="size-4 shrink-0 text-success" aria-hidden="true" />
			{:else}
				<CircleIcon class="size-4 shrink-0" aria-hidden="true" />
			{/if}
			<span>{labels[check.id]()}</span>
			<span class="sr-only">({check.met ? m.auth_pw_rule_met() : m.auth_pw_rule_unmet()})</span>
		</li>
	{/each}
</ul>
