<script lang="ts">
	import { ArrowLeft, User, Calendar, MessageCircle, Eye, ThumbsUp, Heart, Smile, Pin } from 'lucide-svelte';
	import type { PageData } from './$types';

	// Saksside - viser full post med kommentarer og reaksjoner

	let { data }: { data: PageData } = $props();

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

<div class="max-w-4xl mx-auto px-4 py-8 space-y-6">
	<!-- Tilbake-knapp -->
	<a href="/" class="btn btn-ghost btn-sm gap-2">
		<ArrowLeft size={16} />
		Tilbake til oversikt
	</a>

	<!-- Post header -->
	<article class="card bg-base-100 shadow-lg border border-base-300">
		<div class="card-body p-8">
			<!-- Metadata badges -->
			<div class="flex flex-wrap gap-2 mb-4">
				<div class="badge badge-outline badge-lg uppercase">{data.post.category}</div>
				{#if data.post.priority !== 'normal'}
					<div class="badge {priorityColor(data.post.priority)} badge-lg">
						{data.post.priority === 'critical' ? 'KRITISK' : 'Viktig'}
					</div>
				{/if}
				{#if data.post.isPinned}
					<div class="badge badge-primary badge-lg gap-1">
						<Pin size={14} />
						Festet
					</div>
				{/if}
			</div>

			<!-- Tittel -->
			<h1 class="text-3xl md:text-4xl font-bold mb-4 leading-tight">{data.post.title}</h1>

			<!-- Ingress/Sammendrag -->
			<p class="text-lg md:text-xl text-base-content/70 mb-6 leading-relaxed">{data.post.summary}</p>

			<!-- Forfatter og dato -->
			<div class="flex items-center gap-4 text-sm text-base-content/60 mb-6 pb-6 border-b border-base-200">
				<div class="flex items-center gap-3">
					<div class="avatar placeholder">
						<div class="bg-primary text-primary-content rounded-full w-12">
							<span class="text-lg">{data.post.authorName?.charAt(0) || '?'}</span>
						</div>
					</div>
					<div>
						<div class="font-semibold text-base-content flex items-center gap-2">
							<User size={14} />
							{data.post.authorName || 'Ukjent'}
						</div>
						<div class="flex items-center gap-2">
							<Calendar size={14} />
							{formatDate(data.post.createdAt)}
						</div>
					</div>
				</div>
			</div>

			<!-- Innhold -->
			<div class="prose max-w-none mb-8 text-base leading-relaxed">
				{@html data.post.content.replace(/\n/g, '<br>')}
			</div>

			<!-- Statistikk -->
			<div class="flex flex-wrap gap-6 text-sm text-base-content/60 pt-6 border-t border-base-200">
				<div class="flex items-center gap-2">
					<Heart size={16} class="text-error" />
					<span class="font-medium">{data.post.reactions.length}</span>
					<span>reaksjoner</span>
				</div>
				<div class="flex items-center gap-2">
					<MessageCircle size={16} class="text-primary" />
					<span class="font-medium">{data.post.comments.length}</span>
					<span>kommentarer</span>
				</div>
				<div class="flex items-center gap-2">
					<Eye size={16} class="text-info" />
					<span class="font-medium">0</span>
					<span>visninger</span>
				</div>
			</div>

			<!-- Reaksjonsknapper -->
			<div class="flex flex-wrap gap-2 mt-6">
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
		</div>
	</article>

	<!-- Kommentarseksjon (placeholder) -->
	<div class="card bg-base-100 shadow-lg border border-base-300">
		<div class="card-body p-8">
			<h2 class="card-title text-2xl mb-4 flex items-center gap-2">
				<MessageCircle size={24} />
				Kommentarer ({data.post.comments.length})
			</h2>
			<p class="text-base-content/60">Kommentarfunksjonalitet kommer senere...</p>
		</div>
	</div>
</div>
