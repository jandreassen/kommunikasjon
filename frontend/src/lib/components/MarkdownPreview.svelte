<script lang="ts">
	import { marked } from 'marked';
	import DOMPurify from 'dompurify';

	interface Props {
		markdown: string;
		class?: string;
	}

	let { markdown, class: className = '' }: Props = $props();

	const renderedHtml = $derived(() => {
		if (!markdown) return '';

		// Configure marked for security
		marked.setOptions({
			breaks: true,
			gfm: true
		});

		// Convert markdown to HTML
		const rawHtml = marked.parse(markdown) as string;

		// Sanitize HTML to prevent XSS
		return DOMPurify.sanitize(rawHtml, {
			ALLOWED_TAGS: [
				'p', 'br', 'strong', 'em', 'u', 's',
				'h1', 'h2', 'h3', 'h4', 'h5', 'h6',
				'ul', 'ol', 'li',
				'blockquote', 'pre', 'code',
				'a', 'img'
			],
			ALLOWED_ATTR: ['href', 'src', 'alt', 'title', 'target', 'rel']
		});
	});
</script>

<div class="markdown-preview prose prose-sm max-w-none {className}">
	{@html renderedHtml()}
</div>

<style>
	.markdown-preview {
		color: inherit;
	}

	:global(.markdown-preview h1) {
		font-size: 2em;
		font-weight: bold;
		margin: 0.67em 0;
		line-height: 1.2;
	}

	:global(.markdown-preview h2) {
		font-size: 1.5em;
		font-weight: bold;
		margin: 0.75em 0;
		line-height: 1.3;
	}

	:global(.markdown-preview h3) {
		font-size: 1.25em;
		font-weight: bold;
		margin: 0.83em 0;
		line-height: 1.4;
	}

	:global(.markdown-preview p) {
		margin: 1em 0;
		line-height: 1.6;
	}

	:global(.markdown-preview ul) {
		list-style-type: disc;
		padding-left: 1.5em;
		margin: 1em 0;
	}

	:global(.markdown-preview ol) {
		list-style-type: decimal;
		padding-left: 1.5em;
		margin: 1em 0;
	}

	:global(.markdown-preview li) {
		margin: 0.5em 0;
	}

	:global(.markdown-preview code) {
		background-color: #f3f4f6;
		padding: 0.2em 0.4em;
		border-radius: 3px;
		font-family: 'Courier New', monospace;
		font-size: 0.9em;
	}

	:global(.markdown-preview pre) {
		background-color: #1f2937;
		color: #f3f4f6;
		padding: 1em;
		border-radius: 0.5em;
		overflow-x: auto;
		margin: 1em 0;
	}

	:global(.markdown-preview pre code) {
		background-color: transparent;
		padding: 0;
		color: inherit;
		font-size: 0.875em;
	}

	:global(.markdown-preview blockquote) {
		border-left: 4px solid #e5e7eb;
		padding-left: 1em;
		margin: 1em 0;
		color: #6b7280;
		font-style: italic;
	}

	:global(.markdown-preview strong) {
		font-weight: bold;
	}

	:global(.markdown-preview em) {
		font-style: italic;
	}

	:global(.markdown-preview a) {
		color: #3b82f6;
		text-decoration: underline;
	}

	:global(.markdown-preview a:hover) {
		color: #2563eb;
	}

	:global(.markdown-preview img) {
		max-width: 100%;
		height: auto;
		border-radius: 0.5em;
		margin: 1em 0;
	}
</style>
