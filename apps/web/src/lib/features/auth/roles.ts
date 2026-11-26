/**
 * The roles a visitor can register as (API §4.1: public registration accepts only these; admin
 * accounts come from the bootstrap command). A plain module without zod: `next.ts` reads it,
 * and the account menu in every page's top app bar imports `next.ts`, so the form schemas must
 * not ride along (NFR-107).
 */
export const selfServiceRoles = ['seeker', 'employer', 'campus'] as const;
export type SelfServiceRole = (typeof selfServiceRoles)[number];
