<!-- src/lib/components/ReactionBar.svelte -->
<!-- Reaksjonsbar med tre typer: like, love, seen -->
<script lang="ts">
	import { ThumbsUp, Heart, Smile } from 'lucide-svelte';
	import type { ReactionType } from '$lib/stores/reactionsStore';

	interface Props {
		postId: string;
		userReactions: ReactionType[];
		onToggle: (type: ReactionType) => void;
		disabled?: boolean;
	}

	let { postId, userReactions, onToggle, disabled = false }: Props = $props();

	// Derived states for each reaction type
	const hasLike = $derived(userReactions.includes('like'));
	const hasLove = $derived(userReactions.includes('love'));
	const hasSeen = $derived(userReactions.includes('seen'));

	function handleReaction(type: ReactionType) {
		if (!disabled) {
			onToggle(type);
		}
	}
</script>

<div class="flex flex-wrap gap-2">
	<!-- Like button -->
	<button
		onclick={() => handleReaction('like')}
		{disabled}
		class="btn btn-sm gap-2 {hasLike ? 'btn-primary' : 'btn-outline hover:btn-primary'}"
		aria-label="Liker"
		title="Liker"
	>
		<ThumbsUp size={16} class={hasLike ? 'fill-current' : ''} />
		<span>Liker</span>
	</button>

	<!-- Love button -->
	<button
		onclick={() => handleReaction('love')}
		{disabled}
		class="btn btn-sm gap-2 {hasLove ? 'btn-error' : 'btn-outline hover:btn-error'}"
		aria-label="Elsker"
		title="Elsker"
	>
		<Heart size={16} class={hasLove ? 'fill-current' : ''} />
		<span>Elsker</span>
	</button>

	<!-- Seen button -->
	<button
		onclick={() => handleReaction('seen')}
		{disabled}
		class="btn btn-sm gap-2 {hasSeen ? 'btn-success' : 'btn-outline hover:btn-success'}"
		aria-label="Sett"
		title="Sett"
	>
		<Smile size={16} class={hasSeen ? 'fill-current' : ''} />
		<span>Sett</span>
	</button>
</div>
