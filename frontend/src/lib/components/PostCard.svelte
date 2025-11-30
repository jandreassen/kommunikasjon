<!-- src/lib/components/PostCard.svelte -->
<!-- Card-komponent for visning av nyheter i feed. Inkluderer prioritetsstripe og klikk-handling for modal. -->
<script lang="ts">
  import type { Post } from '$lib/types/post';
  import { MessageCircle, Heart, Pin, User, Calendar, Circle, ThumbsUp } from 'lucide-svelte';
  import { readStore } from '$lib/stores/readStore';
  import { reactionsStore } from '$lib/stores/reactionsStore';

  interface Props {
    post: Post;
    commentCount?: number;
    reactionCount?: number;
    onclick?: () => void;
  }

  let { post, commentCount = 0, reactionCount = 0, onclick }: Props = $props();

  // Check if this post has been read (reactive)
  // Subscribe to the store and derive hasRead state
  const hasRead = $derived($readStore[post.id] === true);

  // Get user's reactions for this post
  const userReactions = $derived($reactionsStore[post.id] || []);
  const userReactionCount = $derived(userReactions.length);

  // Total reactions: base reactionCount + user's reactions
  const totalReactions = $derived(reactionCount + userReactionCount);

  const priorityLabel: Record<Post['priority'], string> = {
    normal: 'Normal',
    important: 'Viktig',
    critical: 'Kritisk'
  };

  const priorityBadgeClass: Record<Post['priority'], string> = {
    normal: 'badge-ghost',
    important: 'badge-warning',
    critical: 'badge-error'
  };

  // Farge for prioritetsstripe på venstre side
  const priorityStripeClass: Record<Post['priority'], string> = {
    critical: 'bg-error',
    important: 'bg-warning',
    normal: 'bg-base-300'
  };

  const categoryLabel = (category: string) => category.toUpperCase();
</script>

<div
  class="card bg-base-200 shadow-xl hover:shadow-2xl transition-all duration-300 cursor-pointer"
  onclick={onclick}
  role="button"
  tabindex="0"
  onkeydown={(e) => {
    if ((e.key === 'Enter' || e.key === ' ') && onclick) {
      e.preventDefault();
      onclick();
    }
  }}
>
  <div class="card-body gap-3">
    <!-- Header: Badges og metadata -->
    <div class="flex items-start justify-between gap-2">
      <div class="flex flex-wrap gap-1.5">
        {#if !hasRead}
          <span class="badge badge-primary badge-sm shadow-lg gap-1">
            <Circle size={8} class="fill-current" />
            Ulest
          </span>
        {/if}
        {#if post.isPinned}
          <span class="badge badge-primary badge-sm shadow-lg gap-1">
            <Pin size={11} />
            Festet
          </span>
        {/if}
        <span class={`badge ${priorityBadgeClass[post.priority]} badge-sm shadow-lg`}>
          {priorityLabel[post.priority]}
        </span>
      </div>
      <span class="badge badge-outline badge-sm">
        {categoryLabel(post.category)}
      </span>
    </div>

    <!-- Tittel -->
    <h2 class="card-title text-base line-clamp-2 min-h-[3rem]">
      {post.title}
    </h2>

    <!-- Summary -->
    <p class="text-sm text-base-content/80 line-clamp-2 min-h-[2.5rem]">
      {post.summary}
    </p>

    <!-- Metadata og actions -->
    <div class="flex justify-between items-center pt-2 border-t border-base-200">
      <div class="flex items-center gap-3 text-xs text-base-content/60">
        {#if post.authorName}
          <span class="inline-flex items-center gap-1">
            <User size={13} />
            {post.authorName}
          </span>
        {/if}
        <span class="inline-flex items-center gap-1">
          <Calendar size={13} />
          {new Date(post.createdAt).toLocaleDateString('nb-NO', {
            month: 'short',
            day: 'numeric'
          })}
        </span>
      </div>

      <div class="flex items-center gap-3 text-xs text-base-content/60">
        <span class="inline-flex items-center gap-1">
          <MessageCircle size={13} />
          <span>{commentCount}</span>
        </span>
        <span class="inline-flex items-center gap-1 {userReactionCount > 0 ? 'text-primary font-semibold' : ''}">
          <Heart size={13} class={userReactionCount > 0 ? 'fill-current' : ''} />
          <span>{totalReactions}</span>
        </span>
      </div>
    </div>
  </div>
</div>
