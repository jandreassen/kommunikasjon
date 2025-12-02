<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { Editor } from '@tiptap/core';
	import StarterKit from '@tiptap/starter-kit';
	import Placeholder from '@tiptap/extension-placeholder';

	interface Props {
		value?: string;
		placeholder?: string;
		onchange?: (markdown: string) => void;
	}

	let { value = $bindable(''), placeholder = 'Skriv her...', onchange }: Props = $props();

	let element: HTMLDivElement;
	let editor: Editor | null = null;

	// Convert Markdown to HTML (simple converter for Tiptap)
	function markdownToHTML(md: string): string {
		if (!md) return '';

		let html = md;

		// Headers
		html = html.replace(/^### (.*?)$/gm, '<h3>$1</h3>');
		html = html.replace(/^## (.*?)$/gm, '<h2>$1</h2>');
		html = html.replace(/^# (.*?)$/gm, '<h1>$1</h1>');

		// Bold and italic
		html = html.replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>');
		html = html.replace(/\*(.*?)\*/g, '<em>$1</em>');

		// Code blocks
		html = html.replace(/```\n?(.*?)\n?```/gs, '<pre><code>$1</code></pre>');
		html = html.replace(/`(.*?)`/g, '<code>$1</code>');

		// Lists (simple)
		html = html.replace(/^- (.*?)$/gm, '<li>$1</li>');
		html = html.replace(/(<li>.*?<\/li>\n?)+/gs, '<ul>$&</ul>');

		// Paragraphs (lines that aren't headers/lists/code)
		html = html
			.split('\n\n')
			.map((block) => {
				if (
					block.startsWith('<h') ||
					block.startsWith('<ul>') ||
					block.startsWith('<pre>') ||
					block.trim() === ''
				) {
					return block;
				}
				return `<p>${block}</p>`;
			})
			.join('');

		return html;
	}

	// Convert HTML to Markdown (simple converter)
	function htmlToMarkdown(html: string): string {
		let md = html;

		// Headers
		md = md.replace(/<h1>(.*?)<\/h1>/g, '# $1\n\n');
		md = md.replace(/<h2>(.*?)<\/h2>/g, '## $1\n\n');
		md = md.replace(/<h3>(.*?)<\/h3>/g, '### $1\n\n');

		// Bold and italic
		md = md.replace(/<strong>(.*?)<\/strong>/g, '**$1**');
		md = md.replace(/<em>(.*?)<\/em>/g, '*$1*');

		// Lists
		md = md.replace(/<ul>(.*?)<\/ul>/gs, (match, content) => {
			return content.replace(/<li>(.*?)<\/li>/g, '- $1\n');
		});
		md = md.replace(/<ol>(.*?)<\/ol>/gs, (match, content) => {
			let counter = 1;
			return content.replace(/<li>(.*?)<\/li>/g, () => `${counter++}. $1\n`);
		});

		// Code blocks
		md = md.replace(/<pre><code>(.*?)<\/code><\/pre>/gs, '```\n$1\n```\n');
		md = md.replace(/<code>(.*?)<\/code>/g, '`$1`');

		// Paragraphs
		md = md.replace(/<p>(.*?)<\/p>/g, '$1\n\n');

		// Clean up extra whitespace
		md = md.replace(/\n{3,}/g, '\n\n').trim();

		return md;
	}

	onMount(() => {
		editor = new Editor({
			element,
			extensions: [
				StarterKit.configure({
					heading: {
						levels: [1, 2, 3]
					}
				}),
				Placeholder.configure({
					placeholder
				})
			],
			content: markdownToHTML(value),
			onUpdate: ({ editor }) => {
				const html = editor.getHTML();
				const markdown = htmlToMarkdown(html);
				value = markdown;
				onchange?.(markdown);
			},
			editorProps: {
				attributes: {
					class: 'prose prose-sm max-w-none focus:outline-none min-h-[200px] p-4'
				}
			}
		});
	});

	onDestroy(() => {
		editor?.destroy();
	});

	// Update editor content when value changes externally (e.g., switching from preview)
	$effect(() => {
		if (editor && value !== undefined) {
			const currentContent = htmlToMarkdown(editor.getHTML());
			if (currentContent !== value) {
				editor.commands.setContent(markdownToHTML(value || ''));
			}
		}
	});

	// Toolbar actions
	function toggleBold() {
		editor?.chain().focus().toggleBold().run();
	}

	function toggleItalic() {
		editor?.chain().focus().toggleItalic().run();
	}

	function toggleHeading(level: 1 | 2 | 3) {
		editor?.chain().focus().toggleHeading({ level }).run();
	}

	function toggleBulletList() {
		editor?.chain().focus().toggleBulletList().run();
	}

	function toggleCodeBlock() {
		editor?.chain().focus().toggleCodeBlock().run();
	}

	function isActive(name: string, attrs?: any): boolean {
		return editor?.isActive(name, attrs) ?? false;
	}
</script>

<div class="markdown-editor border border-base-300 rounded-lg overflow-hidden bg-base-100">
	<!-- Toolbar -->
	<div class="toolbar flex flex-wrap gap-1 p-2 border-b border-base-300 bg-base-200">
		<button
			type="button"
			onclick={toggleBold}
			class="btn btn-sm btn-ghost {isActive('bold') ? 'btn-active' : ''}"
			title="Bold (Ctrl+B)"
		>
			<span class="font-bold">B</span>
		</button>

		<button
			type="button"
			onclick={toggleItalic}
			class="btn btn-sm btn-ghost {isActive('italic') ? 'btn-active' : ''}"
			title="Italic (Ctrl+I)"
		>
			<span class="italic">I</span>
		</button>

		<div class="divider divider-horizontal mx-0"></div>

		<button
			type="button"
			onclick={() => toggleHeading(1)}
			class="btn btn-sm btn-ghost {isActive('heading', { level: 1 }) ? 'btn-active' : ''}"
			title="Heading 1"
		>
			H1
		</button>

		<button
			type="button"
			onclick={() => toggleHeading(2)}
			class="btn btn-sm btn-ghost {isActive('heading', { level: 2 }) ? 'btn-active' : ''}"
			title="Heading 2"
		>
			H2
		</button>

		<button
			type="button"
			onclick={() => toggleHeading(3)}
			class="btn btn-sm btn-ghost {isActive('heading', { level: 3 }) ? 'btn-active' : ''}"
			title="Heading 3"
		>
			H3
		</button>

		<div class="divider divider-horizontal mx-0"></div>

		<button
			type="button"
			onclick={toggleBulletList}
			class="btn btn-sm btn-ghost {isActive('bulletList') ? 'btn-active' : ''}"
			title="Bullet List"
		>
			<span>• List</span>
		</button>

		<button
			type="button"
			onclick={toggleCodeBlock}
			class="btn btn-sm btn-ghost {isActive('codeBlock') ? 'btn-active' : ''}"
			title="Code Block"
		>
			<span class="font-mono">&lt;/&gt;</span>
		</button>
	</div>

	<!-- Editor -->
	<div bind:this={element} class="editor-content"></div>
</div>

<style>
	:global(.markdown-editor .ProseMirror) {
		min-height: 200px;
		outline: none;
	}

	:global(.markdown-editor .ProseMirror p.is-editor-empty:first-child::before) {
		content: attr(data-placeholder);
		float: left;
		color: #9ca3af;
		pointer-events: none;
		height: 0;
	}

	:global(.markdown-editor .ProseMirror h1) {
		font-size: 2em;
		font-weight: bold;
		margin: 0.5em 0;
	}

	:global(.markdown-editor .ProseMirror h2) {
		font-size: 1.5em;
		font-weight: bold;
		margin: 0.5em 0;
	}

	:global(.markdown-editor .ProseMirror h3) {
		font-size: 1.25em;
		font-weight: bold;
		margin: 0.5em 0;
	}

	:global(.markdown-editor .ProseMirror ul) {
		list-style-type: disc;
		padding-left: 1.5em;
		margin: 0.5em 0;
	}

	:global(.markdown-editor .ProseMirror ol) {
		list-style-type: decimal;
		padding-left: 1.5em;
		margin: 0.5em 0;
	}

	:global(.markdown-editor .ProseMirror code) {
		background-color: #f3f4f6;
		padding: 0.2em 0.4em;
		border-radius: 3px;
		font-family: monospace;
		font-size: 0.9em;
	}

	:global(.markdown-editor .ProseMirror pre) {
		background-color: #1f2937;
		color: #f3f4f6;
		padding: 1em;
		border-radius: 0.5em;
		overflow-x: auto;
		margin: 0.5em 0;
	}

	:global(.markdown-editor .ProseMirror pre code) {
		background-color: transparent;
		padding: 0;
		color: inherit;
	}

	:global(.markdown-editor .ProseMirror strong) {
		font-weight: bold;
	}

	:global(.markdown-editor .ProseMirror em) {
		font-style: italic;
	}
</style>
