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

<!-- Bruk button i stedet for <a> for å åpne modal -->
<button
  type="button"
  onclick={onclick}
  class="block w-full text-left group cursor-pointer"
>
  <article class="card bg-base-100 shadow-sm hover:shadow-md rounded-2xl border border-base-200 transition-all duration-200 group-hover:border-primary/30 overflow-hidden">
    <div class="flex">
      <!-- Prioritetsstripe på venstre side -->
      <div class={`w-1 rounded-l-2xl ${priorityStripeClass[post.priority]}`}></div>

      <div class="card-body gap-3 p-4 flex-1">
        <!-- Header: Festet-badge og title -->
        <div class="flex items-start justify-between gap-3">
          <div class="flex-1">
            <!-- Ulest-indikator og festet-badge -->
            <div class="flex items-center gap-2 mb-1.5">
              {#if !hasRead}
                <div class="badge badge-sm badge-primary gap-1">
                  <Circle size={8} class="fill-current" />
                  Ulest
                </div>
              {/if}
              {#if post.isPinned}
                <div class="badge badge-sm badge-primary gap-1">
                  <Pin size={11} />
                  Festet
                </div>
              {/if}
            </div>
            <h2 class="text-lg font-semibold leading-snug group-hover:text-primary transition-colors">
              {post.title}
            </h2>
          </div>
          <div class="flex flex-col items-end gap-1">
            <span class={`badge ${priorityBadgeClass[post.priority]} badge-sm font-medium`}>
              {priorityLabel[post.priority]}
            </span>
            <span class="badge badge-outline badge-sm text-xs">
              {categoryLabel(post.category)}
            </span>
          </div>
        </div>

        <!-- Summary -->
        <p class="text-sm text-base-content/80 leading-relaxed line-clamp-2">
          {post.summary}
        </p>

        <!-- Metadata -->
        <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-base-content/60 pt-2 border-t border-base-200/50">
          <div class="flex items-center gap-2.5">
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

          <div class="flex items-center gap-3">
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
  </article>
</button>
