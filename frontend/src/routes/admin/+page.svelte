<script lang="ts">
	import { Newspaper, Settings, Users } from 'lucide-svelte';
</script>

<svelte:head>
	<title>Admin - Kommunikasjon</title>
</svelte:head>

<div class="container mx-auto px-4 py-6 max-w-4xl">
	<h1 class="text-3xl font-bold mb-2">Admin-dashbord</h1>
	<p class="text-base-content/60 mb-8">Administrer innhold og innstillinger</p>

	<!-- Admin cards -->
	<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
		<!-- News admin -->
		<a href="/admin/news" class="card bg-base-100 shadow-lg hover:shadow-xl transition-shadow">
			<div class="card-body">
				<div class="flex items-start gap-4">
					<div class="bg-primary/10 p-3 rounded-lg">
						<Newspaper size={32} class="text-primary" />
					</div>
					<div>
						<h2 class="card-title text-xl mb-2">Nyheter</h2>
						<p class="text-base-content/70 text-sm">
							Opprett, rediger og slett nyheter og meldinger
						</p>
					</div>
				</div>
			</div>
		</a>

		<!-- Segments (future) -->
		<div class="card bg-base-100 shadow-lg opacity-50">
			<div class="card-body">
				<div class="flex items-start gap-4">
					<div class="bg-secondary/10 p-3 rounded-lg">
						<Users size={32} class="text-secondary" />
					</div>
					<div>
						<h2 class="card-title text-xl mb-2">Målgrupper</h2>
						<p class="text-base-content/70 text-sm">
							Administrer segmenter og målgrupper (kommer snart)
						</p>
					</div>
				</div>
			</div>
		</div>

		<!-- Settings (future) -->
		<div class="card bg-base-100 shadow-lg opacity-50">
			<div class="card-body">
				<div class="flex items-start gap-4">
					<div class="bg-accent/10 p-3 rounded-lg">
						<Settings size={32} class="text-accent" />
					</div>
					<div>
						<h2 class="card-title text-xl mb-2">Innstillinger</h2>
						<p class="text-base-content/70 text-sm">
							Konfigurer varsler og preferanser (kommer snart)
						</p>
					</div>
				</div>
			</div>
		</div>
	</div>
</div>
