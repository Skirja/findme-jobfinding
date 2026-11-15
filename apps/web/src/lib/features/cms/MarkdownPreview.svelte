<script lang="ts">
	import { renderMarkdown } from './markdown';

	/**
	 * The rendered markdown of a CMS body (ADR-0030 §9). `renderMarkdown` escapes every HTML
	 * character of the source before its rules add their fixed tags, so the HTML it returns is
	 * safe to place; it is set as the element's content by an attachment.
	 */
	let { source, headingShift = 0 }: { source: string; headingShift?: number } = $props();

	const html = $derived(renderMarkdown(source, headingShift));

	function content(value: string) {
		return (el: HTMLElement) => {
			el.innerHTML = value;
		};
	}
</script>

<div
	class="markdown flex max-w-prose flex-col gap-3 break-words"
	data-testid="markdown-preview"
	{@attach content(html)}
></div>

<style>
	.markdown :global {
		h1 {
			font-size: 1.875rem;
			font-weight: 800;
		}
		h2 {
			font-size: 1.5rem;
			font-weight: 700;
		}
		h3 {
			font-size: 1.25rem;
			font-weight: 600;
		}
		ul {
			list-style: disc;
			padding-left: 1.25rem;
		}
		ol {
			list-style: decimal;
			padding-left: 1.25rem;
		}
		blockquote {
			border-left: 3px solid var(--border);
			padding-left: 0.75rem;
			color: var(--muted-foreground);
		}
		code {
			font-family: var(--font-mono, monospace);
			font-size: 0.875em;
			background: var(--muted);
			border-radius: 0.25rem;
			padding: 0 0.25rem;
		}
		pre {
			overflow-x: auto;
			background: var(--muted);
			border-radius: 0.5rem;
			padding: 0.75rem;
		}
		pre code {
			background: transparent;
			padding: 0;
		}
		a {
			color: var(--primary);
			text-decoration: underline;
		}
	}
</style>
