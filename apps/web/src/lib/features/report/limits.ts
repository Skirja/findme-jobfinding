// The report limits without the zod schema: the "Report" action shows on public pages, which
// load form validation only once the dialog opens (NFR-107).

/** `CreateReportRequest.description`: at most 1000 characters. */
export const DESCRIPTION_MAX = 1000;

/** Characters as the server counts them (code points). */
export function charCount(s: string): number {
	return [...s].length;
}
