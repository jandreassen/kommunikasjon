<!-- src/lib/components/NewsModal.svelte -->
<!-- Modal for å vise full nyhet over feeden. Støtter lukking via knapp, overlay-klikk og Escape-tast. -->
<script lang="ts">
	import { X, AlertCircle, Loader2 } from 'lucide-svelte';
	import PostDetail from './PostDetail.svelte';
	import CommentList from './CommentList.svelte';
	import CommentForm from './CommentForm.svelte';
	import type { GetPostResponse, Comment } from '$lib/types';
	import { getComments, postComment, deleteComment } from '$lib/api/news';

	interface Props {
		isOpen: boolean;
		postData: GetPostResponse | null;
		loading: boolean;
		error: string | null;
		onclose: () => void;
	}

	let { isOpen, postData, loading, error, onclose }: Props = $props();

	// Comments state
	let comments = $state<Comment[]>([]);
	let commentsLoading = $state(false);
	let commentsError = $state<string | null>(null);

	// Load comments when post changes
	$effect(() => {
		if (postData?.post?.id) {
			loadComments(postData.post.id);
		}
	});

	async function loadComments(postId: string) {
		commentsLoading = true;
		commentsError = null;
		try {
			comments = await getComments(postId);
		} catch (err) {
			commentsError = err instanceof Error ? err.message : 'Kunne ikke laste kommentarer';
			console.error('Failed to load comments:', err);
		} finally {
			commentsLoading = false;
		}
	}

	async function handlePostComment(content: string) {
		if (!postData?.post?.id) return;

		try {
			const newComment = await postComment(postData.post.id, content);
			comments = [...comments, newComment];

			// Update stats count
			if (postData.stats) {
				postData.stats.totalComments++;
			}
		} catch (err) {
			throw new Error('Kunne ikke legge til kommentar');
		}
	}

	async function handleDeleteComment(commentId: string) {
		if (!postData?.post?.id) return;

		try {
			const success = await deleteComment(commentId);
			if (success) {
				comments = comments.filter((c) => c.id !== commentId);

				// Update stats count
				if (postData.stats) {
					postData.stats.totalComments--;
				}
			}
		} catch (err) {
			console.error('Failed to delete comment:', err);
		}
	}

	// Håndter Escape-tast
	function handleKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			onclose();
		}
	}

	// Håndter klikk på bakgrunn (overlay)
	function handleOverlayClick(event: MouseEvent) {
		if (event.target === event.currentTarget) {
			onclose();
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

{#if isOpen}
	<!-- Modal overlay -->
	<div
		class="fixed inset-0 z-50 flex items-center justify-center bg-base-300/60 backdrop-blur-sm p-4"
		onclick={handleOverlayClick}
		role="dialog"
		aria-modal="true"
		aria-labelledby="modal-title"
	>
		<!-- Modal content -->
		<div class="bg-base-100 rounded-xl shadow-2xl max-w-3xl w-full max-h-[90vh] overflow-y-auto">
			<!-- Sticky header med lukkeknapp -->
			<div
				class="sticky top-0 bg-base-100 border-b border-base-200 px-6 py-4 flex items-center justify-between z-10 rounded-t-xl"
			>
				<h2 id="modal-title" class="text-base font-semibold">Nyhet</h2>
				<button
					type="button"
					onclick={onclose}
					class="btn btn-ghost btn-sm btn-circle"
					aria-label="Lukk"
				>
					<X size={20} />
				</button>
			</div>

			<!-- Modal body with loading/error/content states -->
			<div class="px-6 py-6">
				{#if loading}
					<!-- Loading state -->
					<div class="flex flex-col items-center justify-center py-16 text-center">
						<Loader2 size={48} class="text-primary animate-spin mb-4" />
						<p class="text-sm text-base-content/60">Laster nyhet...</p>
					</div>
				{:else if error}
					<!-- Error state -->
					<div class="flex flex-col items-center justify-center py-16 text-center">
						<div class="bg-error/10 p-4 rounded-full mb-4">
							<AlertCircle size={48} class="text-error" />
						</div>
						<h3 class="text-base font-semibold mb-2">Kunne ikke laste nyheten</h3>
						<p class="text-sm text-base-content/60 max-w-md">{error}</p>
						<button onclick={onclose} class="btn btn-primary btn-sm mt-6">Lukk</button>
					</div>
				{:else if postData}
					<!-- Success state - show post -->
					<PostDetail post={postData.post} stats={postData.stats} />

					<!-- Comments section -->
					<div class="mt-8 pt-6 border-t border-base-200">
						<h3 class="text-lg font-semibold mb-4">
							Kommentarer ({comments.length})
						</h3>

						<!-- Comment form -->
						<div class="mb-6">
							<CommentForm onSubmit={handlePostComment} />
						</div>

						<!-- Comment list -->
						{#if commentsError}
							<div class="alert alert-error mb-4">
								<AlertCircle size={20} />
								<span>{commentsError}</span>
							</div>
						{/if}

						<CommentList
							{comments}
							loading={commentsLoading}
							onDelete={handleDeleteComment}
						/>
					</div>
				{:else}
					<!-- Fallback state (should not happen) -->
					<div class="flex flex-col items-center justify-center py-16 text-center">
						<p class="text-base-content/60">Ingen data tilgjengelig</p>
					</div>
				{/if}
			</div>
		</div>
	</div>
{/if}
