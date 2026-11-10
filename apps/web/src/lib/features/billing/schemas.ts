import { z } from 'zod';
import { m } from '#lib/paraglide/messages.js';

/** Bounds of `PostPurchaseRequest.quantity` (contract: 1..50). */
export const MIN_CREDITS = 1;
export const MAX_CREDITS = 50;

const quantityError = () => m.billing_v_quantity({ max: MAX_CREDITS });

/**
 * Mirrors `PostPurchaseRequest` (FR-520). Svelte binds `<input type="number">` as a number, or
 * null while it is empty.
 */
export const creditsSchema = z.object({
	quantity: z
		.number({ error: quantityError })
		.int({ error: quantityError })
		.min(MIN_CREDITS, { error: quantityError })
		.max(MAX_CREDITS, { error: quantityError })
		.nullable()
		.refine((v) => v !== null, { error: quantityError })
});

export type CreditsForm = z.infer<typeof creditsSchema>;
