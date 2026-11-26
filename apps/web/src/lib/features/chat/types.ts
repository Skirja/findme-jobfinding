import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type Conversation = S['Conversation'];
export type ConversationStatus = S['ConversationStatus'];
export type Message = S['Message'];
export type PresenceStatus = S['PresenceStatus'];
export type Presence = S['Presence'];
export type Participant = S['Participant'];
export type CursorMeta = S['CursorMeta'];

/** The inbox tabs (FR-411, FR-412), in display order. */
export const conversationStatuses: readonly ConversationStatus[] = [
	'active',
	'archived',
	'blocked'
];

/** One page of the conversation list or the history. */
export interface CursorPage<T> {
	items: T[];
	meta: CursorMeta;
}
