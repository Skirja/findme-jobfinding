const MASK = '•••';

/**
 * The address shown on the "check your email" screen (auth-comms-04): the first and last
 * character of the mailbox name around a fixed mask, so its length stays hidden, and the domain
 * in full, so a typo there is visible. Anything that is not an address shows only the mask.
 */
export function maskEmail(email: string): string {
	const at = email.lastIndexOf('@');
	if (at < 1 || at === email.length - 1) return MASK;
	const local = [...email.slice(0, at)];
	const domain = email.slice(at + 1);
	const tail = local.length > 2 ? local[local.length - 1] : '';
	return `${local[0]}${MASK}${tail}@${domain}`;
}
