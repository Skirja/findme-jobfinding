import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type Plan = S['Plan'];
export type PlanRef = S['PlanRef'];
export type Subscription = S['Subscription'];
export type SubscriptionStatus = S['SubscriptionStatus'];
export type SubscribeResult = S['SubscribeResult'];
export type TrialResult = S['TrialResult'];
export type InvoiceSummary = S['InvoiceSummary'];
export type InvoiceDetail = S['InvoiceDetail'];
export type InvoiceStatus = S['InvoiceStatus'];
export type Transaction = S['Transaction'];
export type PaymentMethod = Transaction['payment_method'];
export type PageMeta = S['PageMeta'];
export type PostCreditPricing = S['PostCreditPricing'];
export type PostPurchase = S['PostPurchase'];
export type PostPurchaseCheckout = S['PostPurchaseCheckout'];
export type PostPurchaseListMeta = S['PostPurchaseListMeta'];

export interface InvoicePage {
	items: InvoiceSummary[];
	meta: PageMeta;
}

export interface PurchasePage {
	items: PostPurchase[];
	meta: PostPurchaseListMeta;
}
