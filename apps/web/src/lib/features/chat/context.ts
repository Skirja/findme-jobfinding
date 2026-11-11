import { getContext, setContext } from 'svelte';
import type { ChatLive } from './live.svelte';

const key = Symbol('chat-live');

/** Provides the live chat of the messages area to its pages. */
export function setChatLive(live: ChatLive) {
	setContext(key, live);
}

/** The live chat of the messages area. */
export function getChatLive(): ChatLive {
	const live = getContext<ChatLive | undefined>(key);
	if (!live) throw new Error('chat live context missing');
	return live;
}
