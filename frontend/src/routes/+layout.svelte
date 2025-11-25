<script lang="ts">
	import '../app.css';
	import favicon from '$lib/assets/favicon.svg';
	import { Bell, Settings, Home } from 'lucide-svelte';

	let { children } = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="min-h-screen bg-base-200">
	<!-- Navigation -->
	<header class="navbar bg-base-100 shadow-sm border-b border-base-300">
		<div class="navbar-start">
			<a href="/" class="btn btn-ghost text-xl font-bold">
				<Home size={24} />
				Elkonor Nyheter
			</a>
		</div>

		<div class="navbar-end gap-2">
			<button class="btn btn-ghost btn-circle" title="Varsler">
				<div class="indicator">
					<Bell size={20} />
					<span class="badge badge-xs badge-primary indicator-item"></span>
				</div>
			</button>
			<a href="/admin" class="btn btn-ghost btn-circle" title="Admin">
				<Settings size={20} />
			</a>
		</div>
	</header>

	<!-- Main content -->
	<main>
		{@render children()}
	</main>

	<!-- Footer -->
	<footer class="footer footer-center p-4 bg-base-100 text-base-content border-t border-base-300 mt-8">
		<aside>
			<p>© {new Date().getFullYear()} Elkonor - Internkommunikasjon</p>
		</aside>
	</footer>
</div>
