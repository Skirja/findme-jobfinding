import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type SavedJobItem = S['SavedJobItem'];
export type SavedJobRef = S['SavedJobRef'];
export type SavedSearch = S['SavedSearch'];
export type SavedSearchFilter = S['SavedSearchFilter'];
export type SavedSearchCreate = S['SavedSearchCreate'];
export type SavedSearchUpdate = S['SavedSearchUpdate'];
export type AlertFrequency = S['AlertFrequency'];
export type PageMeta = S['PageMeta'];

/** A page of saved jobs. */
export interface SavedJobPage {
	items: SavedJobItem[];
	meta: PageMeta;
}
