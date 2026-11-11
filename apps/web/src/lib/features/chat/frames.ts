import { z } from 'zod';

/**
 * Server-to-client WebSocket frames (contracts/websocket/v1/server-frame.schema.json, API §12.4).
 * Frames are parsed, never trusted: an unknown or malformed frame is dropped.
 */
const uuid = z.uuid();
const time = z.string();

export const attachmentSchema = z
	.object({
		file_name: z.string(),
		file_size: z.number(),
		content_type: z.string(),
		url: z.string().nullable()
	})
	.nullable();

export const messageDataSchema = z.object({
	id: uuid,
	conversation_id: uuid,
	sender_id: uuid,
	content: z.string(),
	type: z.enum(['text', 'file', 'system']),
	attachment: attachmentSchema,
	read_at: time.nullable(),
	sent_at: time
});

export const serverFrameSchema = z.discriminatedUnion('type', [
	z.object({
		type: z.literal('connection'),
		request_id: z.string().optional(),
		data: z.object({ status: z.literal('connected'), user_id: uuid })
	}),
	z.object({
		type: z.literal('message'),
		request_id: z.string().optional(),
		data: messageDataSchema
	}),
	z.object({
		type: z.literal('read_receipt'),
		request_id: z.string().optional(),
		data: z.object({ conversation_id: uuid, message_id: uuid, read_at: time, read_by: uuid })
	}),
	z.object({
		type: z.literal('presence'),
		request_id: z.string().optional(),
		data: z.object({
			user_id: uuid,
			status: z.enum(['online', 'away', 'offline']),
			last_seen: time.nullable()
		})
	}),
	z.object({
		type: z.literal('typing'),
		request_id: z.string().optional(),
		data: z.object({ conversation_id: uuid, user_id: uuid, is_typing: z.boolean() })
	}),
	z.object({
		type: z.literal('error'),
		request_id: z.string().optional(),
		data: z.object({ code: z.string(), message: z.string() })
	}),
	z.object({ type: z.literal('pong'), request_id: z.string().optional(), data: z.object({}) })
]);

export type ServerFrame = z.infer<typeof serverFrameSchema>;
export type MessageData = z.infer<typeof messageDataSchema>;

/** Parses one frame; null when it does not match the contract. */
export function parseFrame(raw: unknown): ServerFrame | null {
	if (typeof raw !== 'string') return null;
	try {
		const r = serverFrameSchema.safeParse(JSON.parse(raw));
		return r.success ? r.data : null;
	} catch {
		return null;
	}
}

/** Client-to-server frames (client-frame.schema.json, API §12.3). */
export type ClientFrame =
	| {
			type: 'message';
			request_id: string;
			data: {
				conversation_id: string;
				type: 'text' | 'file';
				content?: string;
				attachment_key?: string;
			};
	  }
	| { type: 'read'; data: { conversation_id: string; message_id: string } }
	| { type: 'typing'; data: { conversation_id: string; is_typing: boolean } }
	| { type: 'ping'; data: { status?: 'online' | 'away' } };

/** The message text rule of the contract (1–2000 characters after trimming, ADR-0023 §8). */
export const MAX_CONTENT = 2000;
export const contentSchema = z
	.string()
	.trim()
	.min(1)
	.refine((s) => [...s].length <= MAX_CONTENT);
