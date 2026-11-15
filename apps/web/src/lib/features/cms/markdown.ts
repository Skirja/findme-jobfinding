/**
 * The in-house markdown renderer of the CMS (ADR-0030 §9). It supports a subset: headings
 * `#`–`###`, paragraphs, bold, italic, inline code, fenced code, unordered and ordered
 * lists, blockquotes and links with http(s) or relative URLs.
 *
 * Safety by construction: every HTML character of the source is escaped first, and the rules
 * only ever add a fixed set of tags without attributes, except `href` on links, whose value
 * is checked by {@link safeHref} and stays escaped. No raw HTML from the source is ever
 * rendered.
 */

const ESCAPES: Record<string, string> = {
	'&': '&amp;',
	'<': '&lt;',
	'>': '&gt;',
	'"': '&quot;',
	"'": '&#39;'
};

const UNESCAPES: Record<string, string> = Object.fromEntries(
	Object.entries(ESCAPES).map(([k, v]) => [v, k])
);

function escapeHtml(s: string): string {
	return s.replace(/[&<>"']/g, (c) => ESCAPES[c]);
}

function unescapeHtml(s: string): string {
	return s.replace(/&(amp|lt|gt|quot|#39);/g, (e) => UNESCAPES[e]);
}

/**
 * The URL a link may point to: an absolute `http:`/`https:` URL, or a relative URL without
 * any scheme. Anything with a colon that is not http(s) (`javascript:`, `data:`, `mailto:`,
 * ...) is refused, so a scheme hidden by case, whitespace or encoding never passes. A
 * relative URL that starts with two slashes or backslashes (`//host`, `\\host`, `/\host`,
 * `\/host`) is protocol-relative to a browser, which reads `\` as `/` and drops tabs and
 * newlines, so it would leave the site: it is refused too.
 */
export function safeHref(raw: string): string | null {
	const url = raw.trim();
	if (url === '') return null;
	if (/^https?:\/\//i.test(url)) return url;
	if (/^[/\\]{2}/.test(url.replace(/[\t\n\r]/g, ''))) return null;
	return url.includes(':') ? null : url;
}

// Placeholders are delimited by a NUL character, which is removed from the source first.
const HOLE = '\u0000';

/** Inline rules on already escaped text: code spans, links, bold, italic. */
function inline(escaped: string): string {
	const holes: string[] = [];
	const hold = (html: string) => `${HOLE}${holes.push(html) - 1}${HOLE}`;

	let s = escaped.replace(/`([^`]+)`/g, (_, code: string) => hold(`<code>${code}</code>`));
	// The URL may hold one level of balanced parentheses, as CommonMark allows.
	s = s.replace(/\[([^\]]+)\]\(((?:[^()\s]|\([^()\s]*\))+)\)/g, (_, text: string, url: string) => {
		const href = safeHref(unescapeHtml(url));
		const label = emphasis(text);
		return hold(
			href === null
				? label
				: `<a href="${escapeHtml(href)}" rel="nofollow noopener noreferrer">${label}</a>`
		);
	});
	s = emphasis(s);
	const restore = new RegExp(`${HOLE}(\\d+)${HOLE}`, 'g');
	return s.replace(restore, (_, i: string) => holes[Number(i)]);
}

function emphasis(s: string): string {
	return s
		.replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
		.replace(/__(.+?)__/g, '<strong>$1</strong>')
		.replace(/\*([^*]+)\*/g, '<em>$1</em>')
		.replace(/(^|[^\p{L}\p{N}_])_([^_]+)_(?![\p{L}\p{N}_])/gu, '$1<em>$2</em>');
}

const FENCE = /^```/;
const HEADING = /^(#{1,3})\s+(.*)$/;
const QUOTE = /^&gt;\s?(.*)$/;
const BULLET = /^[-*+]\s+(.*)$/;
const NUMBERED = /^\d+\.\s+(.*)$/;

function startsBlock(line: string): boolean {
	return (
		FENCE.test(line) ||
		HEADING.test(line) ||
		QUOTE.test(line) ||
		BULLET.test(line) ||
		NUMBERED.test(line)
	);
}

/** Block rules on escaped lines. */
function blocks(lines: string[], headingShift: number): string {
	const out: string[] = [];
	let i = 0;
	while (i < lines.length) {
		const line = lines[i];
		if (line.trim() === '') {
			i++;
			continue;
		}
		if (FENCE.test(line)) {
			const code: string[] = [];
			i++;
			while (i < lines.length && !FENCE.test(lines[i])) code.push(lines[i++]);
			i++;
			out.push(`<pre><code>${code.join('\n')}</code></pre>`);
			continue;
		}
		const heading = HEADING.exec(line);
		if (heading) {
			const level = Math.min(heading[1].length + headingShift, 6);
			out.push(`<h${level}>${inline(heading[2].trim())}</h${level}>`);
			i++;
			continue;
		}
		if (QUOTE.test(line)) {
			const inner: string[] = [];
			while (i < lines.length && QUOTE.test(lines[i])) {
				inner.push((QUOTE.exec(lines[i]) as RegExpExecArray)[1]);
				i++;
			}
			out.push(`<blockquote>${blocks(inner, headingShift)}</blockquote>`);
			continue;
		}
		const list = BULLET.test(line) ? BULLET : NUMBERED.test(line) ? NUMBERED : null;
		if (list) {
			const items: string[] = [];
			while (i < lines.length && list.test(lines[i])) {
				items.push(`<li>${inline((list.exec(lines[i]) as RegExpExecArray)[1].trim())}</li>`);
				i++;
			}
			const tag = list === BULLET ? 'ul' : 'ol';
			out.push(`<${tag}>${items.join('')}</${tag}>`);
			continue;
		}
		const para: string[] = [];
		while (
			i < lines.length &&
			lines[i].trim() !== '' &&
			(para.length === 0 || !startsBlock(lines[i]))
		) {
			para.push(lines[i].trim());
			i++;
		}
		out.push(`<p>${inline(para.join(' '))}</p>`);
	}
	return out.join('');
}

/**
 * Renders the markdown subset to HTML; the source is escaped before any rule applies.
 * `headingShift` moves every heading down that many levels (at most `h6`), so a page that
 * has its own `h1` keeps it single (ADR-0031 §6).
 */
export function renderMarkdown(source: string, headingShift = 0): string {
	const escaped = escapeHtml(source.replaceAll(HOLE, ''));
	return blocks(escaped.split(/\r?\n/), headingShift);
}
