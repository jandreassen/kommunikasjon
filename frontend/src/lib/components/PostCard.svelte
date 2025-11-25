<!-- src/lib/components/PostCard.svelte -->
<!-- Card-komponent for visning av nyheter i feed. Inkluderer prioritetsstripe og klikk-handling for modal. -->
<script lang="ts">
  import type { Post } from '$lib/types/post';
  import { MessageCircle, Heart, Pin, User, Calendar } from 'lucide-svelte';

  export let post: Post;
  export let commentCount: number = 0;
  export let reactionCount: number = 0;
  export let onclick: (() => void) | undefined = undefined;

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
            {#if post.isPinned}
              <div class="badge badge-sm badge-primary gap-1 mb-1.5">
                <Pin size={11} />
                Festet
              </div>
            {/if}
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
            <span class="inline-flex items-center gap-1">
              <Heart size={13} />
              <span>{reactionCount}</span>
            </span>
          </div>
        </div>
      </div>
    </div>
  </article>
</button>
