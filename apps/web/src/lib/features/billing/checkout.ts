/**
 * Sends the browser to the payment provider's checkout page: a full navigation away from the
 * SPA, to a URL `safeCheckoutUrl` already accepted.
 */
export function openCheckout(url: string): void {
	window.location.assign(url);
}
