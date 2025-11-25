<!-- src/lib/components/NewsModal.svelte -->
<!-- Modal for å vise full nyhet over feeden. Støtter lukking via knapp, overlay-klikk og Escape-tast. -->
<script lang="ts">
	import { X } from 'lucide-svelte';
	import PostDetail from './PostDetail.svelte';
	import type { PostDetail as PostDetailType } from '$lib/api/news';

	export let post: PostDetailType | null;
	export let onclose: () => void;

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

{#if post}
	<!-- Modal overlay -->
	<div
		class="fixed inset-0 z-50 flex items-center justify-center bg-base-300/60 backdrop-blur-sm p-4"
		onclick={handleOverlayClick}
		role="dialog"
		aria-modal="true"
		aria-labelledby="modal-title"
	>
		<!-- Modal content -->
		<div class="bg-base-100 rounded-2xl shadow-xl max-w-3xl w-full max-h-[90vh] overflow-y-auto">
			<!-- Sticky header med lukkeknapp -->
			<div class="sticky top-0 bg-base-100 border-b border-base-200 px-6 py-4 flex items-center justify-between z-10 rounded-t-2xl">
				<h2 id="modal-title" class="text-lg font-semibold">Nyhet</h2>
				<button
					type="button"
					onclick={onclose}
					class="btn btn-ghost btn-sm btn-circle"
					aria-label="Lukk"
				>
					<X size={20} />
				</button>
			</div>

			<!-- Post content -->
			<div class="px-6 py-6">
				<PostDetail {post} />
			</div>
		</div>
	</div>
{/if}
