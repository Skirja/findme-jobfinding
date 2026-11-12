import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type Recommendation = S['Recommendation'];
export type RecommendedJob = S['RecommendedJob'];
export type CursorMeta = S['CursorMeta'];
export type SkillGap = S['SkillGap'];

/** One cursor page of recommendations. */
export interface RecommendationPage {
	items: Recommendation[];
	meta: CursorMeta;
}
