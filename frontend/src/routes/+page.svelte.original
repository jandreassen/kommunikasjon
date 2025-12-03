<!-- src/routes/+page.svelte -->
<!-- Feed-side med nyheter. Åpner nyheter i modal i stedet for fullside-navigasjon. -->
<script lang="ts">
	import PostCard from '$lib/components/PostCard.svelte';
	import NewsModal from '$lib/components/NewsModal.svelte';
	import { Search, Filter, Inbox } from 'lucide-svelte';
	import { getPostById, NewsApiError } from '$lib/api/news';
	import type { PageData } from './$types';
	import type { GetPostResponse } from '$lib/types';

	type PriorityFilter = 'all' | 'normal' | 'important' | 'critical';

	let { data }: { data: PageData } = $props();

	let searchTerm = $state('');
	let selectedCategory = $state<string | 'all'>('all');
	let selectedPriority = $state<PriorityFilter>('all');

	// Modal state
	let modalOpen = $state(false);
	let modalLoading = $state(false);
	let modalError = $state<string | null>(null);
	let modalPostData = $state<GetPostResponse | null>(null);

	// Åpne post i modal
	async function openPost(postId: string) {
		// Open modal immediately in loading state
		modalOpen = true;
		modalLoading = true;
		modalError = null;
		modalPostData = null;

		try {
			// Fetch post data from API
			const postData = await getPostById(fetch, postId);
			modalPostData = postData;
			modalLoading = false;
		} catch (error) {
			modalLoading = false;

			// Handle specific error types
			if (error instanceof NewsApiError) {
				if (error.statusCode === 404) {
					modalError = 'Denne nyheten finnes ikke lenger.';
				} else if (error.error === 'NETWORK_ERROR') {
					modalError = error.message;
				} else {
					modalError = 'Kunne ikke laste nyheten. Prøv igjen senere.';
				}
			} else {
				// Unexpected error
				console.error('Unexpected error loading post:', error);
				modalError = 'En uventet feil oppstod. Prøv igjen senere.';
			}
		}
	}

	// Lukk modal
	function closeModal() {
		modalOpen = false;
		modalLoading = false;
		modalError = null;
		modalPostData = null;
	}

	// Hent unike kategorier fra posts for filteret
	const categories = $derived(Array.from(new Set(data.posts.map((p) => p.category))));

	// Filtrering basert på søk, kategori og prioritet
	const filteredPosts = $derived(
		data.posts.filter((postWithMeta) => {
			const matchesCategory =
				selectedCategory === 'all' ? true : postWithMeta.category === selectedCategory;

			const matchesPriority =
				selectedPriority === 'all' ? true : postWithMeta.priority === selectedPriority;

			const term = searchTerm.trim().toLowerCase();
			const matchesSearch =
				term.length === 0
					? true
					: postWithMeta.title.toLowerCase().includes(term) ||
						postWithMeta.summary.toLowerCase().includes(term) ||
						postWithMeta.content.toLowerCase().includes(term);

			return matchesCategory && matchesPriority && matchesSearch;
		})
	);

	const activeFilters = $derived(
		(selectedCategory !== 'all' ? 1 : 0) +
			(selectedPriority !== 'all' ? 1 : 0) +
			(searchTerm.trim().length > 0 ? 1 : 0)
	);
</script>

<div class="max-w-5xl mx-auto px-4 py-6 md:py-8 space-y-6">
	<!-- Mock data notice -->
	{#if data.usingMockData}
		<div class="alert alert-warning shadow-sm">
			<svg
				xmlns="http://www.w3.org/2000/svg"
				class="stroke-current shrink-0 h-6 w-6"
				fill="none"
				viewBox="0 0 24 24"
				><path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
				/></svg
			>
			<div>
				<h3 class="font-bold">Kjører i utviklingsmodus</h3>
				<div class="text-sm">
					Kunne ikke koble til backend – viser mock-data. Start backend på
					<code class="px-1.5 py-0.5 bg-base-100 rounded text-xs">localhost:8080</code> for ekte
					data.
				</div>
			</div>
		</div>
	{/if}

	<!-- Header med tittel, beskrivelse og søk -->
	<header class="flex flex-col md:flex-row md:items-start md:justify-between gap-4">
		<div class="flex-1">
			<h1 class="text-2xl md:text-3xl font-semibold">Elkonor Nyheter</h1>
			<p class="text-sm md:text-base text-base-content/70 mt-1">
				Intern informasjon, driftsmeldinger og faglige oppdateringer – filtrert for deg.
			</p>
		</div>

		<div class="md:w-72">
			<label class="input input-bordered flex items-center gap-2">
				<Search size={18} class="text-base-content/40" />
				<input
					type="text"
					class="grow"
					placeholder="Søk i saker..."
					bind:value={searchTerm}
				/>
			</label>
		</div>
	</header>

	<!-- Kompakt filterpanel (toolbar-stil) -->
	<div class="flex flex-wrap gap-3 items-end bg-base-200 p-4 rounded-xl shadow-lg">
		<div class="flex items-center gap-2 mr-2">
			<Filter size={16} class="text-base-content/60" />
			{#if activeFilters > 0}
				<span class="badge badge-primary badge-sm shadow-lg">{activeFilters}</span>
			{/if}
		</div>

		<div class="form-control">
			<label class="label py-0 pb-1" for="category-select">
				<span class="label-text text-xs uppercase tracking-wide text-base-content/70"
					>Kategori</span
				>
			</label>
			<select
				id="category-select"
				class="select select-sm select-bordered min-w-[10rem]"
				bind:value={selectedCategory}
			>
				<option value="all">Alle kategorier</option>
				{#each categories as category}
					<option value={category}>{category.toUpperCase()}</option>
				{/each}
			</select>
		</div>

		<div class="form-control">
			<label class="label py-0 pb-1" for="priority-select">
				<span class="label-text text-xs uppercase tracking-wide text-base-content/70"
					>Prioritet</span
				>
			</label>
			<select
				id="priority-select"
				class="select select-sm select-bordered min-w-[10rem]"
				bind:value={selectedPriority}
			>
				<option value="all">Alle</option>
				<option value="normal">Normal</option>
				<option value="important">Viktig</option>
				<option value="critical">Kritisk</option>
			</select>
		</div>
	</div>

	<!-- Results header -->
	<div class="flex items-center justify-between px-1">
		<h2 class="text-base font-medium text-base-content/70">
			{#if activeFilters > 0}
				Filtrerte resultater
			{:else}
				Alle nyheter
			{/if}
			<span class="text-sm ml-1"> ({filteredPosts.length}) </span>
		</h2>
	</div>

	<!-- Posts list -->
	<section class="space-y-3">
		{#if filteredPosts.length === 0}
			<div class="card bg-base-200 shadow-xl">
				<div class="card-body items-center text-center p-12">
					<Inbox size={48} class="text-base-content/30 mb-4" />
					<h3 class="text-base font-semibold mb-2">Ingen resultater funnet</h3>
					<p class="text-sm text-base-content/60">
						Prøv å justere filteret eller søket for å finne det du leter etter.
					</p>
				</div>
			</div>
		{:else}
			<div class="space-y-3">
				{#each filteredPosts as postWithMeta}
					<PostCard
						post={postWithMeta}
						commentCount={postWithMeta.commentCount}
						reactionCount={postWithMeta.reactionCount}
						onclick={() => openPost(postWithMeta.id)}
					/>
				{/each}
			</div>
		{/if}
	</section>
</div>

<!-- Modal for visning av full post -->
<NewsModal
	isOpen={modalOpen}
	postData={modalPostData}
	loading={modalLoading}
	error={modalError}
	onclose={closeModal}
/>
