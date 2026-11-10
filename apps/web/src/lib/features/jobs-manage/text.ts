/** A block of a plain-text job description. */
export type Block = { kind: 'paragraph'; text: string } | { kind: 'list'; items: string[] };

/**
 * Splits plain text into paragraphs and bullet lists: consecutive lines that start with "- "
 * or "* " form a list, a blank line ends a paragraph, other lines stay in their paragraph.
 */
export function blocks(text: string): Block[] {
	const out: Block[] = [];
	let para: string[] = [];
	let list: string[] = [];
	const flushPara = () => {
		if (para.length > 0) out.push({ kind: 'paragraph', text: para.join('\n') });
		para = [];
	};
	const flushList = () => {
		if (list.length > 0) out.push({ kind: 'list', items: list });
		list = [];
	};
	for (const raw of text.replace(/\r\n?/g, '\n').split('\n')) {
		const line = raw.trim();
		const bullet = /^[-*]\s+(.*)$/.exec(line);
		if (bullet) {
			flushPara();
			list.push(bullet[1]);
		} else if (line === '') {
			flushPara();
			flushList();
		} else {
			flushList();
			para.push(line);
		}
	}
	flushPara();
	flushList();
	return out;
}
