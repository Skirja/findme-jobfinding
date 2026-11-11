import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type ResumeAnalysis = S['ResumeAnalysis'];
export type Suggestion = S['Suggestion'];
export type SuggestionType = S['SuggestionType'];
export type Priority = S['Priority'];
export type CareerPath = S['CareerPath'];
export type GapSkill = S['GapSkill'];
export type PathStep = S['PathStep'];
export type Resource = S['Resource'];
export type ResourceType = S['ResourceType'];
export type PageMeta = S['PageMeta'];

/** One page of a history list. */
export interface HistoryPage<T> {
	items: T[];
	meta: PageMeta;
}
