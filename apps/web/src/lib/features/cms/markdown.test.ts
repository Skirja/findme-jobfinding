import { describe, expect, it } from 'vitest';
import { renderMarkdown, safeHref } from './markdown';

// TC-ADMIN-720 (ADR-0030 §9): the CMS preview renders a markdown subset and never raw HTML.
describe('TC-ADMIN-720 markdown is escaped first', () => {
	it('escapes every HTML character of the source', () => {
		const out = renderMarkdown('<script>alert("x")</script> & \'q\'');
		expect(out).not.toContain('<script');
		expect(out).toContain('&lt;script&gt;alert(&quot;x&quot;)&lt;/script&gt; &amp; &#39;q&#39;');
	});

	it('does not let attributes or tags through inside any rule', () => {
		const out = renderMarkdown(
			[
				'# <img src=x onerror=alert(1)>',
				'**<b>bold</b>**',
				'- <iframe src="https://evil.test">',
				'> <a href="javascript:alert(1)">x</a>',
				'`<em>`'
			].join('\n')
		);
		expect(out).not.toMatch(/<(img|b|iframe|em)[\s>]/);
		expect(out).not.toContain('<a href="javascript');
		expect(out).toContain('&lt;img src=x onerror=alert(1)&gt;');
		expect(out).toContain('<code>&lt;em&gt;</code>');
	});

	it('keeps the content of a fenced block literal and escaped', () => {
		expect(renderMarkdown('```\n**x** <b>\n# y\n```')).toBe(
			'<pre><code>**x** &lt;b&gt;\n# y</code></pre>'
		);
	});
});

describe('TC-ADMIN-720 markdown links', () => {
	it('drops javascript:, data: and any other non-http scheme, keeping the text', () => {
		for (const url of [
			'javascript:alert(1)',
			'JaVaScRiPt:alert(1)',
			'java%0ascript:alert(1)',
			'data:text/html,hi',
			'vbscript:msgbox',
			'mailto:a@b.test'
		]) {
			const out = renderMarkdown(`[klik](${url})`);
			expect(out).toBe('<p>klik</p>');
			expect(out).not.toContain('href');
		}
		expect(safeHref('javascript:alert(1)')).toBeNull();
		expect(safeHref(' javascript:alert(1)')).toBeNull();
	});

	it('links http(s) and relative URLs, escaped in the attribute', () => {
		expect(renderMarkdown('[a](https://findme.test/x?a=1&b=2)')).toBe(
			'<p><a href="https://findme.test/x?a=1&amp;b=2" rel="nofollow noopener noreferrer">a</a></p>'
		);
		expect(renderMarkdown('[b](/blog/tips)')).toBe(
			'<p><a href="/blog/tips" rel="nofollow noopener noreferrer">b</a></p>'
		);
		expect(renderMarkdown('[c](#top)')).toContain('href="#top"');
		expect(renderMarkdown('[d](http://a.test)')).toContain('href="http://a.test"');
	});

	it('refuses protocol-relative and backslash URLs that leave the site', () => {
		for (const url of [
			'//evil.test/x',
			'\\\\evil.test/x',
			'/\\evil.test/x',
			'\\/evil.test/x',
			' //evil.test',
			'/\t/evil.test',
			'/\n/evil.test'
		]) {
			expect(safeHref(url), JSON.stringify(url)).toBeNull();
		}
		expect(renderMarkdown('[x](//evil.test/x)')).toBe('<p>x</p>');
		expect(renderMarkdown('[x](/\\evil.test)')).not.toContain('href');
		expect(safeHref('/blog/tips')).toBe('/blog/tips');
		expect(safeHref('blog/tips')).toBe('blog/tips');
		expect(safeHref('./a//b')).toBe('./a//b');
	});

	it('cannot break out of the href with a quote', () => {
		const out = renderMarkdown('[x](https://a.test/"onmouseover="alert(1))');
		expect(out).not.toContain('" onmouseover');
		expect(out).not.toMatch(/href="[^"]*"onmouseover/);
	});
});

describe('TC-ADMIN-720 markdown subset', () => {
	it('renders headings up to level 3', () => {
		expect(renderMarkdown('# A\n## B\n### C\n#### D')).toBe(
			'<h1>A</h1><h2>B</h2><h3>C</h3><p>#### D</p>'
		);
	});

	it('renders paragraphs, bold, italic and inline code', () => {
		expect(renderMarkdown('Satu **tebal** dan *miring*\nbaris dua\n\nDua `kode` __b__ _i_')).toBe(
			'<p>Satu <strong>tebal</strong> dan <em>miring</em> baris dua</p>' +
				'<p>Dua <code>kode</code> <strong>b</strong> <em>i</em></p>'
		);
	});

	it('does not format inside inline code', () => {
		expect(renderMarkdown('`**x**`')).toBe('<p><code>**x**</code></p>');
	});

	it('renders unordered and ordered lists and blockquotes', () => {
		expect(renderMarkdown('- a\n* b\n\n1. satu\n2. dua\n\n> kutipan\n> lanjut')).toBe(
			'<ul><li>a</li><li>b</li></ul>' +
				'<ol><li>satu</li><li>dua</li></ol>' +
				'<blockquote><p>kutipan lanjut</p></blockquote>'
		);
	});

	it('renders an empty source as nothing', () => {
		expect(renderMarkdown('')).toBe('');
		expect(renderMarkdown('\n\n')).toBe('');
	});
});
