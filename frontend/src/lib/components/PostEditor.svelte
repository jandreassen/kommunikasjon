<!-- src/lib/components/PostEditor.svelte -->
<!-- Editor for creating and updating news posts (admin) -->
<script lang="ts">
	import { Save, X, AlertCircle, Eye } from 'lucide-svelte';
	import type { Post, PostPriority } from '$lib/types';
	import MarkdownEditor from './MarkdownEditor.svelte';
	import MarkdownPreview from './MarkdownPreview.svelte';

	interface Props {
		post?: Post; // If editing existing post
		onSave: (data: PostFormData) => Promise<void>;
		onCancel: () => void;
		saving?: boolean;
	}

	export interface PostFormData {
		title: string;
		summary: string;
		content: string;
		category: string;
		priority: PostPriority;
		segmentIds: string[];
		isPinned: boolean;
	}

	let { post, onSave, onCancel, saving = false }: Props = $props();

	// Form state
	let title = $state(post?.title || '');
	let summary = $state(post?.summary || '');
	let content = $state(post?.content || '');
	let category = $state(post?.category || 'GENERELT');
	let priority = $state<PostPriority>(post?.priority || 'normal');
	let segmentIds = $state<string[]>(post?.segmentIds || []);
	let isPinned = $state(post?.isPinned || false);

	// Editor mode toggle
	let showPreview = $state(false);

	// Validation state
	let errors = $state<Record<string, string>>({});
	let touched = $state<Record<string, boolean>>({});

	// Validation rules
	const MIN_TITLE_LENGTH = 3;
	const MAX_TITLE_LENGTH = 200;
	const MIN_SUMMARY_LENGTH = 10;
	const MAX_SUMMARY_LENGTH = 500;
	const MIN_CONTENT_LENGTH = 20;
	const MAX_CONTENT_LENGTH = 10000;

	// Available categories (later from backend/config)
	const categories = ['GENERELT', 'HMS', 'IT', 'FAG', 'DRIFT', 'PERSONAL', 'ØKONOMI'];

	// Available segments (real UUIDs from database)
	// TODO: Fetch dynamically from backend GET /api/news/segments
	const availableSegments = [
		{ id: '00000000-0000-0000-0000-000000000001', name: 'Alle brukere' },
		{ id: '00000000-0000-0000-0000-000000000002', name: 'Alle i Elkonor-kjeden' },
		{ id: '00000000-0000-0000-0000-000000000003', name: 'Alle montører' },
		{ id: '00000000-0000-0000-0000-000000000004', name: 'Alle prosjektledere' }
	];

	// Validate form (only validates touched fields during typing)
	function validate() {
		const newErrors: Record<string, string> = {};

		// Only validate touched fields
		if (touched.title) {
			if (!title.trim()) {
				newErrors.title = 'Tittel er påkrevd';
			} else if (title.length < MIN_TITLE_LENGTH) {
				newErrors.title = `Tittel må være minst ${MIN_TITLE_LENGTH} tegn`;
			} else if (title.length > MAX_TITLE_LENGTH) {
				newErrors.title = `Tittel kan ikke være mer enn ${MAX_TITLE_LENGTH} tegn`;
			}
		}

		if (touched.summary) {
			if (!summary.trim()) {
				newErrors.summary = 'Sammendrag er påkrevd';
			} else if (summary.length < MIN_SUMMARY_LENGTH) {
				newErrors.summary = `Sammendrag må være minst ${MIN_SUMMARY_LENGTH} tegn`;
			} else if (summary.length > MAX_SUMMARY_LENGTH) {
				newErrors.summary = `Sammendrag kan ikke være mer enn ${MAX_SUMMARY_LENGTH} tegn`;
			}
		}

		if (touched.content) {
			if (!content.trim()) {
				newErrors.content = 'Innhold er påkrevd';
			} else if (content.length < MIN_CONTENT_LENGTH) {
				newErrors.content = `Innhold må være minst ${MIN_CONTENT_LENGTH} tegn`;
			} else if (content.length > MAX_CONTENT_LENGTH) {
				newErrors.content = `Innhold kan ikke være mer enn ${MAX_CONTENT_LENGTH} tegn`;
			}
		}

		if (touched.segments) {
			if (segmentIds.length === 0) {
				newErrors.segments = 'Du må velge minst én målgruppe';
			}
		}

		errors = newErrors;
		return Object.keys(newErrors).length === 0;
	}

	// Validate all fields (used on submit)
	function validateAll() {
		const newErrors: Record<string, string> = {};

		if (!title.trim()) {
			newErrors.title = 'Tittel er påkrevd';
		} else if (title.length < MIN_TITLE_LENGTH) {
			newErrors.title = `Tittel må være minst ${MIN_TITLE_LENGTH} tegn`;
		} else if (title.length > MAX_TITLE_LENGTH) {
			newErrors.title = `Tittel kan ikke være mer enn ${MAX_TITLE_LENGTH} tegn`;
		}

		if (!summary.trim()) {
			newErrors.summary = 'Sammendrag er påkrevd';
		} else if (summary.length < MIN_SUMMARY_LENGTH) {
			newErrors.summary = `Sammendrag må være minst ${MIN_SUMMARY_LENGTH} tegn`;
		} else if (summary.length > MAX_SUMMARY_LENGTH) {
			newErrors.summary = `Sammendrag kan ikke være mer enn ${MAX_SUMMARY_LENGTH} tegn`;
		}

		if (!content.trim()) {
			newErrors.content = 'Innhold er påkrevd';
		} else if (content.length < MIN_CONTENT_LENGTH) {
			newErrors.content = `Innhold må være minst ${MIN_CONTENT_LENGTH} tegn`;
		} else if (content.length > MAX_CONTENT_LENGTH) {
			newErrors.content = `Innhold kan ikke være mer enn ${MAX_CONTENT_LENGTH} tegn`;
		}

		if (segmentIds.length === 0) {
			newErrors.segments = 'Du må velge minst én målgruppe';
		}

		errors = newErrors;
		return Object.keys(newErrors).length === 0;
	}

	// Handle field blur
	function handleBlur(field: string) {
		touched[field] = true;
		validate();
	}

	// Handle segment toggle
	function toggleSegment(segmentId: string) {
		if (segmentIds.includes(segmentId)) {
			segmentIds = segmentIds.filter((id) => id !== segmentId);
		} else {
			segmentIds = [...segmentIds, segmentId];
		}
		if (touched.segments) {
			validate();
		}
	}

	// Handle form submission
	async function handleSubmit() {
		// Mark all fields as touched
		touched = {
			title: true,
			summary: true,
			content: true,
			segments: true
		};

		if (!validateAll()) {
			return;
		}

		const formData: PostFormData = {
			title: title.trim(),
			summary: summary.trim(),
			content: content.trim(),
			category,
			priority,
			segmentIds,
			isPinned
		};

		await onSave(formData);
	}

	// Derived state
	const isValid = $derived(Object.keys(errors).length === 0);
	const isEditing = $derived(!!post);
</script>

<div class="card bg-base-200 shadow-xl">
	<div class="card-body">
		<!-- Header -->
		<div class="flex items-center justify-between mb-6 pb-4 border-b border-base-300">
			<h2 class="card-title text-2xl">
				{isEditing ? 'Rediger sak' : 'Ny sak'}
			</h2>
			<button class="btn btn-ghost btn-sm btn-circle" onclick={onCancel} disabled={saving}>
				<X size={20} />
			</button>
		</div>

		<form onsubmit={(e) => { e.preventDefault(); handleSubmit(); }} class="space-y-6">
			<!-- Main Content Section -->
			<div class="bg-base-100 rounded-lg p-5 space-y-5 border border-base-300">
				<h3 class="text-sm font-semibold text-base-content/70 uppercase tracking-wide">Innhold</h3>

				<!-- Title -->
				<div class="form-control">
					<label class="label" for="title">
						<span class="label-text font-semibold">Tittel *</span>
						<span class="label-text-alt text-xs">
							{title.length}/{MAX_TITLE_LENGTH}
						</span>
					</label>
					<input
						id="title"
						type="text"
						bind:value={title}
						onblur={() => handleBlur('title')}
						placeholder="Skriv en beskrivende tittel..."
						class="input input-bordered w-full bg-base-200"
						class:input-error={touched.title && errors.title}
						disabled={saving}
						maxlength={MAX_TITLE_LENGTH}
					/>
					{#if touched.title && errors.title}
						<label class="label">
							<span class="label-text-alt text-error flex items-center gap-1">
								<AlertCircle size={14} />
								{errors.title}
							</span>
						</label>
					{/if}
				</div>

				<!-- Summary -->
				<div class="form-control">
					<label class="label" for="summary">
						<span class="label-text font-semibold">Sammendrag *</span>
						<span class="label-text-alt text-xs">
							{summary.length}/{MAX_SUMMARY_LENGTH}
						</span>
					</label>
					<textarea
						id="summary"
						bind:value={summary}
						onblur={() => handleBlur('summary')}
						placeholder="Kort sammendrag som vises i listen..."
						class="textarea textarea-bordered h-20 w-full bg-base-200"
						class:textarea-error={touched.summary && errors.summary}
						disabled={saving}
						maxlength={MAX_SUMMARY_LENGTH}
					></textarea>
					{#if touched.summary && errors.summary}
						<label class="label">
							<span class="label-text-alt text-error flex items-center gap-1">
								<AlertCircle size={14} />
								{errors.summary}
							</span>
						</label>
					{/if}
				</div>

				<!-- Content (Markdown Editor) -->
				<div class="form-control">
					<div class="label">
						<span class="label-text font-semibold">Innhold *</span>
						<div class="flex items-center gap-2">
							<span class="label-text-alt text-xs">
								{content.length}/{MAX_CONTENT_LENGTH}
							</span>
							<button
								type="button"
								onclick={() => showPreview = !showPreview}
								class="btn btn-xs btn-ghost gap-1"
								disabled={saving}
							>
								<Eye size={14} />
								{showPreview ? 'Rediger' : 'Forhåndsvis'}
							</button>
						</div>
					</div>

					{#if showPreview}
						<!-- Preview Mode -->
						<div class="border border-base-300 rounded-lg p-4 bg-base-200 min-h-[400px]">
							{#if content.trim()}
								<MarkdownPreview markdown={content} />
							{:else}
								<p class="text-base-content/40 text-sm">Ingen innhold å forhåndsvise</p>
							{/if}
						</div>
					{:else}
						<!-- Editor Mode -->
						<MarkdownEditor
							bind:value={content}
							placeholder="Skriv det fulle innholdet her med Markdown..."
							onchange={(markdown) => {
								content = markdown;
								touched.content = true;
								validate();
							}}
						/>
					{/if}

					{#if touched.content && errors.content}
						<label class="label">
							<span class="label-text-alt text-error flex items-center gap-1">
								<AlertCircle size={14} />
								{errors.content}
							</span>
						</label>
					{/if}
				</div>
			</div>

			<!-- Settings Section -->
			<div class="bg-base-100 rounded-lg p-5 space-y-5 border border-base-300">
				<h3 class="text-sm font-semibold text-base-content/70 uppercase tracking-wide">Innstillinger</h3>

				<!-- Category and Priority in row -->
				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					<!-- Category -->
					<div class="form-control">
						<label class="label" for="category">
							<span class="label-text font-semibold">Kategori</span>
						</label>
						<select
							id="category"
							bind:value={category}
							class="select select-bordered w-full bg-base-200"
							disabled={saving}
						>
							{#each categories as cat}
								<option value={cat}>{cat}</option>
							{/each}
						</select>
					</div>

					<!-- Priority -->
					<div class="form-control">
						<label class="label" for="priority">
							<span class="label-text font-semibold">Prioritet</span>
						</label>
						<select
							id="priority"
							bind:value={priority}
							class="select select-bordered w-full bg-base-200"
							disabled={saving}
						>
							<option value="normal">Normal</option>
							<option value="important">Viktig</option>
							<option value="critical">Kritisk</option>
						</select>
					</div>
				</div>

				<!-- Segments -->
				<div class="form-control">
					<div class="label">
						<span class="label-text font-semibold">Målgruppe *</span>
					</div>
					<div class="flex flex-wrap gap-2">
						{#each availableSegments as segment}
							<button
								type="button"
								onclick={() => toggleSegment(segment.id)}
								class="btn btn-sm"
								class:btn-primary={segmentIds.includes(segment.id)}
								class:btn-outline={!segmentIds.includes(segment.id)}
								disabled={saving}
							>
								{segment.name}
							</button>
						{/each}
					</div>
					{#if touched.segments && errors.segments}
						<label class="label">
							<span class="label-text-alt text-error flex items-center gap-1">
								<AlertCircle size={14} />
								{errors.segments}
							</span>
						</label>
					{/if}
				</div>

				<!-- Is Pinned -->
				<div class="form-control">
					<label class="label cursor-pointer justify-start gap-3">
						<input
							type="checkbox"
							bind:checked={isPinned}
							class="checkbox checkbox-primary"
							disabled={saving}
						/>
						<span class="label-text font-semibold">Fest denne saken øverst i feeden</span>
					</label>
				</div>
			</div>

			<!-- Actions -->
			<div class="card-actions justify-end gap-2 pt-2 border-t border-base-300">
				<button
					type="button"
					onclick={onCancel}
					class="btn btn-ghost"
					disabled={saving}
				>
					Avbryt
				</button>
				<button
					type="submit"
					class="btn btn-primary gap-2"
					disabled={saving}
				>
					{#if saving}
						<span class="loading loading-spinner loading-sm"></span>
						Lagrer...
					{:else}
						<Save size={18} />
						{isEditing ? 'Lagre endringer' : 'Opprett sak'}
					{/if}
				</button>
			</div>
		</form>
	</div>
</div>
