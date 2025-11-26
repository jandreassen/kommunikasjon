<!-- src/lib/components/PostDetail.svelte -->
<!-- Gjenbrukbar komponent for full visning av en post. Brukes både i modal og fullside-visning. -->
<script lang="ts">
	import { User, Calendar, MessageCircle, Eye, ThumbsUp, Heart, Smile, Pin } from 'lucide-svelte';
	import type { Post, PostStats } from '$lib/types';

	interface Props {
		post: Post;
		stats: PostStats;
	}

	let { post, stats }: Props = $props();

	const formatDate = (dateString: string) => {
		const date = new Date(dateString);
		return date.toLocaleDateString('nb-NO', {
			day: 'numeric',
			month: 'long',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	};

	const priorityColor = (priority: string) => {
		switch (priority) {
			case 'critical':
				return 'badge-error';
			case 'important':
				return 'badge-warning';
			default:
				return 'badge-ghost';
		}
	};
</script>

<article class="prose prose-sm md:prose-base max-w-none">
	<!-- Metadata badges -->
	<div class="flex flex-wrap gap-2 mb-4 not-prose">
		<div class="badge badge-outline badge-lg uppercase">{post.category}</div>
		{#if post.priority !== 'normal'}
			<div class="badge {priorityColor(post.priority)} badge-lg">
				{post.priority === 'critical' ? 'KRITISK' : 'Viktig'}
			</div>
		{/if}
		{#if post.isPinned}
			<div class="badge badge-primary badge-lg gap-1">
				<Pin size={14} />
				Festet
			</div>
		{/if}
	</div>

	<!-- Tittel -->
	<h1 class="text-2xl md:text-3xl font-semibold mb-3 leading-tight">{post.title}</h1>

	<!-- Ingress/Sammendrag -->
	<p class="text-base text-base-content/80 mt-2 mb-6 leading-relaxed not-prose">
		{post.summary}
	</p>

	<!-- Forfatter og dato -->
	<div
		class="flex items-center gap-4 text-sm text-base-content/60 mb-6 pb-4 border-b border-base-200 not-prose"
	>
		<div class="flex items-center gap-3">
			<div class="avatar placeholder">
				<div class="bg-primary text-primary-content rounded-full w-10">
					<span class="text-base">{post.authorName?.charAt(0) || '?'}</span>
				</div>
			</div>
			<div>
				<div class="font-semibold text-base-content flex items-center gap-2">
					<User size={14} />
					{post.authorName || 'Ukjent'}
				</div>
				<div class="flex items-center gap-2 text-xs">
					<Calendar size={13} />
					{formatDate(post.createdAt)}
				</div>
			</div>
		</div>
	</div>

	<!-- Innhold (prose-formatert) -->
	<div class="mb-6">
		{@html post.content.replace(/\n/g, '<br>')}
	</div>

	<!-- Statistikk -->
	<div
		class="flex flex-wrap gap-6 text-sm text-base-content/60 pt-4 border-t border-base-200 not-prose"
	>
		<div class="flex items-center gap-2">
			<Heart size={16} class="text-error" />
			<span class="font-medium">{stats.totalReactions}</span>
			<span>reaksjoner</span>
		</div>
		<div class="flex items-center gap-2">
			<MessageCircle size={16} class="text-primary" />
			<span class="font-medium">{stats.totalComments}</span>
			<span>kommentarer</span>
		</div>
		<div class="flex items-center gap-2">
			<Eye size={16} class="text-info" />
			<span class="font-medium">{stats.totalReads}</span>
			<span>visninger</span>
		</div>
		<div class="flex items-center gap-2">
			<User size={16} class="text-success" />
			<span class="font-medium">{stats.uniqueReaders}</span>
			<span>unike lesere</span>
		</div>
	</div>

	<!-- Reaksjonsknapper -->
	<div class="flex flex-wrap gap-2 mt-6 not-prose">
		<button class="btn btn-outline btn-sm gap-2 hover:btn-primary">
			<ThumbsUp size={16} />
			Liker
		</button>
		<button class="btn btn-outline btn-sm gap-2 hover:btn-error">
			<Heart size={16} />
			Elsker
		</button>
		<button class="btn btn-outline btn-sm gap-2 hover:btn-success">
			<Smile size={16} />
			Hyggelig
		</button>
	</div>

	<!-- Kommentarseksjon (placeholder) -->
	<div class="card bg-base-50 mt-8 not-prose">
		<div class="card-body">
			<h2 class="card-title text-xl flex items-center gap-2">
				<MessageCircle size={20} />
				Kommentarer ({stats.totalComments})
			</h2>
			<p class="text-base-content/60 text-sm">Kommentarfunksjonalitet kommer senere...</p>
		</div>
	</div>
</article>
