import { m } from '#lib/paraglide/messages.js';
import { UPLOAD_RULES, type FileProblem, type UploadKind } from './upload';

/** The message for a file rejected before upload. */
export function fileProblemMessage(kind: UploadKind, problem: FileProblem): string {
	switch (problem) {
		case 'empty':
			return m.profile_file_empty();
		case 'size':
			return m.profile_file_size({ max: Math.round(UPLOAD_RULES[kind].maxBytes / (1024 * 1024)) });
		default:
			return m.profile_file_type();
	}
}
