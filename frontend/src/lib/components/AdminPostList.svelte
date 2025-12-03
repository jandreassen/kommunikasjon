<!-- src/lib/components/AdminPostList.svelte -->
<!-- Admin list of posts with edit/delete actions -->
<script lang="ts">
	import { Edit, Trash2, Pin, AlertTriangle } from 'lucide-svelte';
	import type { Post } from '$lib/types';

	interface Props {
		posts: Post[];
		loading?: boolean;
		onEdit: (post: Post) => void;
		onDelete: (postId: string) => void;
	}

	let { posts, loading = false, onEdit, onDelete }: Props = $props();

	// State for delete confirmation
	let deleteConfirmId = $state<string | null>(null);

	function handleDeleteClick(postId: string) {
		deleteConfirmId = postId;
	}

	function handleDeleteConfirm(postId: string) {
		onDelete(postId);
		deleteConfirmId = null;
	}

	function handleDeleteCancel() {
		deleteConfirmId = null;
	}

	const formatDate = (dateString: string) => {
		const date = new Date(dateString);
		return date.toLocaleDateString('nb-NO', {
			day: 'numeric',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	};

	const priorityBadgeClass = (priority: string) => {
		switch (priority) {
			case 'critical':
				return 'badge-error';
			case 'important':
				return 'badge-warning';
			default:
				return 'badge-ghost';
		}
	};

	const priorityLabel = (priority: string) => {
		switch (priority) {
			case 'critical':
				return 'Kritisk';
			case 'important':
				return 'Viktig';
			default:
				return 'Normal';
		}
	};
</script>

<div class="space-y-3">
	{#if loading}
		<!-- Loading skeleton -->
		{#each Array(3) as _}
			<div class="card bg-base-100 shadow">
				<div class="card-body">
					<div class="flex justify-between items-start">
						<div class="space-y-2 flex-1">
							<div class="skeleton h-6 w-3/4"></div>
							<div class="skeleton h-4 w-full"></div>
							<div class="skeleton h-4 w-1/2"></div>
						</div>
						<div class="skeleton h-10 w-24"></div>
					</div>
				</div>
			</div>
		{/each}
	{:else if posts.length === 0}
		<!-- Empty state -->
		<div class="card bg-base-100 shadow">
			<div class="card-body text-center py-12">
				<p class="text-base-content/60">Ingen saker funnet</p>
				<p class="text-sm text-base-content/40">Opprett din første sak for å komme i gang</p>
			</div>
		</div>
	{:else}
		<!-- Post list -->
		{#each posts as post (post.id)}
			<div class="card bg-base-100 shadow hover:shadow-lg transition-shadow">
				<div class="card-body">
					<div class="flex justify-between items-start gap-4">
						<!-- Post info -->
						<div class="flex-1 min-w-0">
							<!-- Title and badges -->
							<div class="flex flex-wrap items-center gap-2 mb-2">
								<h3 class="text-lg font-semibold truncate">{post.title}</h3>
								{#if post.isPinned}
									<div class="badge badge-primary badge-sm gap-1">
										<Pin size={12} />
										Festet
									</div>
								{/if}
								<div class="badge {priorityBadgeClass(post.priority)} badge-sm">
									{priorityLabel(post.priority)}
								</div>
								<div class="badge badge-outline badge-sm uppercase">
									{post.category}
								</div>
							</div>

							<!-- Summary -->
							<p class="text-sm text-base-content/70 mb-3 line-clamp-2">
								{post.summary}
							</p>

							<!-- Metadata -->
							<div class="flex flex-wrap items-center gap-4 text-xs text-base-content/60">
								<span>Av {post.authorName || 'Ukjent'}</span>
								<span>•</span>
								<span>{formatDate(post.createdAt)}</span>
								{#if post.createdAt !== post.updatedAt}
									<span>•</span>
									<span class="italic">Oppdatert {formatDate(post.updatedAt)}</span>
								{/if}
							</div>
						</div>

						<!-- Actions -->
						<div class="flex gap-2">
							<button
								onclick={() => onEdit(post)}
								class="btn btn-ghost btn-sm gap-1"
								title="Rediger"
							>
								<Edit size={16} />
								Rediger
							</button>
							<button
								onclick={() => handleDeleteClick(post.id)}
								class="btn btn-ghost btn-sm gap-1 text-error hover:bg-error hover:text-error-content"
								title="Slett"
							>
								<Trash2 size={16} />
								Slett
							</button>
						</div>
					</div>

					<!-- Delete confirmation (shown inline when active) -->
					{#if deleteConfirmId === post.id}
						<div class="alert alert-warning mt-4">
							<AlertTriangle size={20} />
							<div class="flex-1">
								<h4 class="font-semibold">Er du sikker?</h4>
								<p class="text-sm">Dette vil permanent slette saken og alle kommentarer/reaksjoner.</p>
							</div>
							<div class="flex gap-2">
								<button
									onclick={handleDeleteCancel}
									class="btn btn-sm btn-ghost"
								>
									Avbryt
								</button>
								<button
									onclick={() => handleDeleteConfirm(post.id)}
									class="btn btn-sm btn-error"
								>
									Ja, slett
								</button>
							</div>
						</div>
					{/if}
				</div>
			</div>
		{/each}
	{/if}
</div>
