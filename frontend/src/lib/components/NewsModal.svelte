<!-- src/lib/components/NewsModal.svelte -->
<!-- Modal for å vise full nyhet over feeden. Støtter lukking via knapp, overlay-klikk og Escape-tast. -->
<script lang="ts">
	import { X, AlertCircle, Loader2 } from 'lucide-svelte';
	import PostDetail from './PostDetail.svelte';
	import type { GetPostResponse } from '$lib/types';

	interface Props {
		isOpen: boolean;
		postData: GetPostResponse | null;
		loading: boolean;
		error: string | null;
		onclose: () => void;
	}

	let { isOpen, postData, loading, error, onclose }: Props = $props();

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
