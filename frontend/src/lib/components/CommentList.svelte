<!-- src/lib/components/CommentList.svelte -->
<!-- Viser liste med kommentarer for en post -->
<script lang="ts">
	import { User, Calendar, Trash2 } from 'lucide-svelte';
	import type { Comment } from '$lib/types';

	interface Props {
		comments: Comment[];
		loading?: boolean;
		currentUserId?: string;
		onDelete?: (commentId: string) => void;
	}

	let { comments, loading = false, currentUserId = 'user-current', onDelete }: Props = $props();

	const formatDate = (dateString: string) => {
		const date = new Date(dateString);
		const now = new Date();
		const diffMs = now.getTime() - date.getTime();
		const diffMins = Math.floor(diffMs / 60000);
		const diffHours = Math.floor(diffMs / 3600000);
		const diffDays = Math.floor(diffMs / 86400000);

		if (diffMins < 1) return 'Nå nettopp';
		if (diffMins < 60) return `${diffMins} min siden`;
		if (diffHours < 24) return `${diffHours} t siden`;
		if (diffDays < 7) return `${diffDays} d siden`;

		return date.toLocaleDateString('nb-NO', {
			day: 'numeric',
			month: 'short',
			year: date.getFullYear() !== now.getFullYear() ? 'numeric' : undefined
		});
	};

	function handleDelete(commentId: string) {
		if (onDelete && confirm('Er du sikker på at du vil slette denne kommentaren?')) {
			onDelete(commentId);
		}
	}
</script>

{#if loading}
	<!-- Loading skeleton -->
	<div class="space-y-4">
		{#each [1, 2, 3] as _}
			<div class="flex gap-3 animate-pulse">
				<div class="avatar placeholder">
					<div class="bg-base-300 rounded-full w-10"></div>
				</div>
				<div class="flex-1 space-y-2">
					<div class="h-4 bg-base-300 rounded w-32"></div>
					<div class="h-3 bg-base-300 rounded w-full"></div>
					<div class="h-3 bg-base-300 rounded w-2/3"></div>
				</div>
			</div>
		{/each}
	</div>
{:else if comments.length === 0}
	<!-- Empty state -->
	<div class="text-center py-8 text-base-content/60">
		<p class="text-sm">Ingen kommentarer ennå. Vær den første til å kommentere!</p>
	</div>
{:else}
	<!-- Comment list -->
	<div class="space-y-4">
		{#each comments as comment (comment.id)}
			<div class="flex gap-3 group">
				<!-- Avatar -->
				<div class="avatar placeholder flex-shrink-0">
					<div class="bg-primary text-primary-content rounded-full w-10">
						<span class="text-sm">{comment.authorName?.charAt(0) || '?'}</span>
					</div>
				</div>

				<!-- Comment content -->
				<div class="flex-1 min-w-0">
					<!-- Author and time -->
					<div class="flex items-center gap-2 mb-1">
						<span class="font-semibold text-sm text-base-content flex items-center gap-1">
							<User size={13} />
							{comment.authorName || 'Ukjent'}
						</span>
						<span class="text-xs text-base-content/50 flex items-center gap-1">
							<Calendar size={12} />
							{formatDate(comment.createdAt)}
						</span>

						<!-- Delete button (only for own comments) -->
						{#if onDelete && comment.authorId === currentUserId}
							<button
								onclick={() => handleDelete(comment.id)}
								class="btn btn-ghost btn-xs opacity-0 group-hover:opacity-100 transition-opacity ml-auto"
								aria-label="Slett kommentar"
								title="Slett kommentar"
							>
								<Trash2 size={14} class="text-error" />
							</button>
						{/if}
					</div>

					<!-- Comment text -->
					<div class="text-sm text-base-content leading-relaxed break-words">
						{comment.content}
					</div>
				</div>
			</div>
		{/each}
	</div>
{/if}
