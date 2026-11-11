import { isApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';
import { FrameError } from './socket.svelte';
import type { Conversation, Message, Participant, PresenceStatus } from './types';

/** The other participant of a conversation, as the reader sees it. */
export function otherOf(
	c: Conversation,
	me: string
): Participant & { organization?: string | null } {
	if (c.seeker.id === me)
		return { ...c.employer, organization: c.employer.organization?.name ?? null };
	return c.seeker;
}

/** A display name, with a fallback while User is unreachable. */
export function nameOf(p: { full_name: string | null }): string {
	return p.full_name ?? m.chat_unknown_user();
}

/** Initials for the avatar fallback. */
export function initials(name: string): string {
	const parts = name.trim().split(/\s+/).filter(Boolean);
	return (parts[0]?.[0] ?? '?').toUpperCase() + (parts[1]?.[0] ?? '').toUpperCase();
}

/** The label of a presence state (FR-409). */
export function presenceLabel(p: PresenceStatus): string {
	return p === 'online'
		? m.chat_presence_online()
		: p === 'away'
			? m.chat_presence_away()
			: m.chat_presence_offline();
}

/** The one-line preview of the last message. */
export function previewOf(c: Conversation, me: string): string {
	const last = c.last_message;
	if (!last) return m.chat_no_messages_yet();
	const text = last.type === 'file' ? m.chat_preview_file({ name: last.content }) : last.content;
	return last.sender_id === me ? m.chat_preview_you({ text }) : text;
}

/** HH:mm today, else a short date, in the UI locale. */
export function clock(iso: string, locale: string, now: Date = new Date()): string {
	const d = new Date(iso);
	const sameDay = d.toDateString() === now.toDateString();
	return new Intl.DateTimeFormat(
		locale,
		sameDay ? { hour: '2-digit', minute: '2-digit' } : { day: 'numeric', month: 'short' }
	).format(d);
}

/** A file size like "1,2 MB". */
export function fileSize(bytes: number, locale: string): string {
	const fmt = new Intl.NumberFormat(locale, { maximumFractionDigits: 1 });
	if (bytes < 1024) return `${fmt.format(bytes)} B`;
	if (bytes < 1024 * 1024) return `${fmt.format(bytes / 1024)} KB`;
	return `${fmt.format(bytes / (1024 * 1024))} MB`;
}

/** Whether my message was read (FR-408). */
export function isRead(msg: Message): boolean {
	return msg.read_at !== null;
}

/** A user-facing message for a failed chat call or frame (API §15 codes). */
export function chatErrorMessage(err: unknown): string {
	const code = isApiError(err) ? err.code : err instanceof FrameError ? err.code : '';
	switch (code) {
		case 'INVALID_STATE':
			return m.chat_err_blocked();
		case 'NOT_FOUND':
			return m.chat_err_not_found();
		case 'RATE_LIMITED':
			return m.chat_err_rate_limited();
		case 'INVALID_FILE':
			return m.chat_err_invalid_file();
		case 'UPLOAD_NOT_FOUND':
			return m.chat_err_upload_expired();
		case 'VALIDATION_FAILED':
			return m.chat_err_validation();
		case 'SERVICE_UNAVAILABLE':
			return m.chat_err_unavailable();
		case 'ORGANIZATION_NOT_FOUND':
			return m.chat_err_no_organization();
		case 'TIMEOUT':
			return m.chat_err_timeout();
		default:
			return m.chat_err_generic();
	}
}
