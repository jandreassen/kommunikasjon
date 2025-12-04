<!-- src/routes/admin/news/+page.svelte -->
<!-- Admin page for managing news posts (CRUD) -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { Plus, ArrowLeft, AlertTriangle } from 'lucide-svelte';
	import type { Post } from '$lib/types';
	import { getPosts, createPost, updatePost, deletePost } from '$lib/api/news';
	import type { CreatePostRequest, UpdatePostRequest } from '$lib/api/news';
	import PostEditor, { type PostFormData } from '$lib/components/PostEditor.svelte';
	import PostCard from '$lib/components/PostCard.svelte';

	// State
	let posts = $state<Post[]>([]);
	let loading = $state(true);
	let saving = $state(false);
	let error = $state<string | null>(null);

	// Editor state
	let showEditor = $state(false);
	let editingPost = $state<Post | undefined>(undefined);

	// Delete confirmation state
	let deleteConfirmId = $state<string | null>(null);

	// Loading skeleton data
	const skeletonItems = [1, 2, 3];

	// Load posts on mount
	onMount(async () => {
		await loadPosts();
	});

	async function loadPosts() {
		try {
			loading = true;
			error = null;
			const response = await getPosts();
			posts = response.posts;
		} catch (err) {
			console.error('Failed to load posts:', err);
			error = 'Kunne ikke laste saker. Prøv igjen senere.';
		} finally {
			loading = false;
		}
	}

	function handleNewPost() {
		editingPost = undefined;
		showEditor = true;
	}

	function handleEditPost(post: Post) {
		editingPost = post;
		showEditor = true;
	}

	function handleCancelEdit() {
		showEditor = false;
		editingPost = undefined;
	}

	async function handleSavePost(data: PostFormData) {
		try {
			saving = true;
			error = null;

			if (editingPost) {
				// Update existing post
				const updateData: UpdatePostRequest = data;
				const updatedPost = await updatePost(editingPost.id, updateData);

				// Update in local list
				const index = posts.findIndex((p) => p.id === editingPost.id);
				if (index !== -1) {
					posts[index] = updatedPost;
				}
			} else {
				// Create new post
				const createData: CreatePostRequest = data;
				const newPost = await createPost(createData);

				// Add to beginning of list
				posts = [newPost, ...posts];
			}

			// Close editor
			showEditor = false;
			editingPost = undefined;
		} catch (err) {
			console.error('Failed to save post:', err);
			error = 'Kunne ikke lagre saken. Prøv igjen.';
		} finally {
			saving = false;
		}
	}

	function handleDeleteClick(postId: string) {
		deleteConfirmId = postId;
	}

	function handleDeleteCancel() {
		deleteConfirmId = null;
	}

	async function handleDeleteConfirm(postId: string) {
		try {
			error = null;
			const success = await deletePost(postId);

			if (success) {
				// Remove from local list
				posts = posts.filter((p) => p.id !== postId);
				deleteConfirmId = null;
			} else {
				error = 'Kunne ikke slette saken.';
			}
		} catch (err) {
			console.error('Failed to delete post:', err);
			error = 'Kunne ikke slette saken. Prøv igjen.';
		}
	}
</script>

<svelte:head>
	<title>Administrer nyheter - Kommunikasjon</title>
</svelte:head>

<div class="container mx-auto px-4 py-6 max-w-6xl">
	<!-- Header -->
	<div class="flex items-center justify-between mb-6">
		<div>
			<div class="flex items-center gap-2 mb-2">
				<a href="/admin" class="btn btn-ghost btn-sm gap-1">
					<ArrowLeft size={16} />
					Tilbake
				</a>
			</div>
			<h1 class="text-3xl font-bold">Administrer nyheter</h1>
			<p class="text-base-content/60 mt-1">Opprett, rediger og slett nyheter og meldinger</p>
		</div>
		{#if !showEditor}
			<button onclick={handleNewPost} class="btn btn-primary gap-2">
				<Plus size={20} />
				Ny sak
			</button>
		{/if}
	</div>

	<!-- Error alert -->
	{#if error}
		<div class="alert alert-error mb-6">
			<span>{error}</span>
			<button onclick={() => (error = null)} class="btn btn-sm btn-ghost">Lukk</button>
		</div>
	{/if}

	<!-- Editor (shown when creating/editing) -->
	{#if showEditor}
		<div class="mb-6">
			<PostEditor
				post={editingPost}
				onSave={handleSavePost}
				onCancel={handleCancelEdit}
				{saving}
			/>
		</div>
	{/if}

	<!-- Post list -->
	{#if !showEditor}
		<div class="space-y-4">
			{#if loading}
				<!-- Loading skeleton -->
				{#each skeletonItems as item (item)}
					<div class="card bg-base-200 shadow-xl">
						<div class="card-body">
							<div class="flex justify-between items-start">
								<div class="space-y-2 flex-1">
									<div class="skeleton h-6 w-3/4"></div>
									<div class="skeleton h-4 w-full"></div>
									<div class="skeleton h-4 w-1/2"></div>
								</div>
								<div class="skeleton h-10 w-10 rounded-full"></div>
							</div>
						</div>
					</div>
				{/each}
			{:else if posts.length === 0}
				<!-- Empty state -->
				<div class="card bg-base-200 shadow-xl">
					<div class="card-body text-center py-12">
						<p class="text-base-content/60">Ingen saker funnet</p>
						<p class="text-sm text-base-content/40">Opprett din første sak for å komme i gang</p>
					</div>
				</div>
			{:else}
				<!-- Post cards -->
				{#each posts as post (post.id)}
					<div class="relative">
						<PostCard
							{post}
							adminMode={true}
							onEdit={handleEditPost}
							onDelete={handleDeleteClick}
						/>

						<!-- Delete confirmation modal (shown below card) -->
						{#if deleteConfirmId === post.id}
							<div class="alert alert-warning shadow-lg mt-4">
								<AlertTriangle size={24} />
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
				{/each}
			{/if}
		</div>
	{/if}
</div>
