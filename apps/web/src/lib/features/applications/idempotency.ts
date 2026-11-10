/**
 * A fresh `Idempotency-Key` (a v4 UUID). `crypto.randomUUID` exists only in secure contexts
 * (https or localhost); elsewhere the key is built from `crypto.getRandomValues`, which every
 * context has.
 */
export function newIdempotencyKey(
	c: Pick<Crypto, 'getRandomValues'> & Partial<Pick<Crypto, 'randomUUID'>> = crypto
): string {
	if (typeof c.randomUUID === 'function') return c.randomUUID();
	const b = c.getRandomValues(new Uint8Array(16));
	b[6] = (b[6] & 0x0f) | 0x40;
	b[8] = (b[8] & 0x3f) | 0x80;
	const h = Array.from(b, (x) => x.toString(16).padStart(2, '0')).join('');
	return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`;
}
