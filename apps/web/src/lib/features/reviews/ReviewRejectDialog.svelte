<script lang="ts">
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { toast } from 'svelte-sonner';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { submitError } from '#lib/features/admin/errors.js';
	import { REASON_MAX } from '#lib/features/admin/schemas.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { createReviewDecision } from './queries';
	import {
		charCount,
		rejectReviewBody,
		rejectReviewSchema,
		type RejectReviewForm
	} from './schemas';
	import type { AdminCompanyReview } from './types';

	/**
	 * Rejects a review with a required reason (FR-1104). The reason is kept only in the
	 * moderation log, and the seeker is not told (ADR-0032 §5, §6).
	 */
	let { review = $bindable() }: { review: AdminCompanyReview | null } = $props();

	const decide = createReviewDecision();
	let formError = $state<string | null>(null);

	const initial = (): RejectReviewForm => ({ reason: '' });

	const form = superForm(defaults(initial(), zod4(rejectReviewSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(rejectReviewSchema),
		async onUpdate({ form: f }) {
			formError = null;
			const target = review;
			if (!f.valid || !target) return;
			try {
				await decide.mutateAsync({
					kind: 'reject',
					id: target.id,
					body: rejectReviewBody(f.data)
				});
				toast.success(m.review_admin_rejected());
				close();
			} catch (err) {
				formError = submitError(f, err);
			}
		}
	});
	const { form: formData, enhance, submitting } = form;
	const reasonLength = $derived(charCount($formData.reason.trim()));

	function close() {
		review = null;
		formError = null;
		form.reset({ data: initial() });
	}
</script>

<Dialog.Root
	open={review !== null}
	onOpenChange={(open) => {
		if (!open) close();
	}}
>
	<Dialog.Content data-testid="review-reject-dialog">
		<Dialog.Header>
			<Dialog.Title>{m.review_admin_reject_title()}</Dialog.Title>
			<Dialog.Description>{m.review_admin_reject_body()}</Dialog.Description>
		</Dialog.Header>
		<FormAlert message={formError} />
		<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
			<Form.Field {form} name="reason">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.admin_field_reason()}</Form.Label>
						<Textarea
							{...props}
							rows={4}
							placeholder={m.review_admin_reason_placeholder()}
							bind:value={$formData.reason}
							data-testid="review-reject-reason"
						/>
					{/snippet}
				</Form.Control>
				<Form.Description>
					{m.admin_field_count({ count: reasonLength, max: REASON_MAX })}
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>
			<Dialog.Footer>
				<Dialog.Close class={buttonVariants({ variant: 'outline' })} disabled={$submitting}>
					{m.admin_cancel()}
				</Dialog.Close>
				<Form.Button
					disabled={$submitting}
					variant="destructive"
					data-testid="review-reject-submit"
				>
					{$submitting ? m.admin_rejecting() : m.review_admin_reject()}
				</Form.Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
