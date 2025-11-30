<script lang="ts">
	import { navigating } from '$app/stores';
	import '../app.css';

	let { children } = $props();

	// Show loading bar during navigation
	let isNavigating = $derived($navigating !== null);
</script>

<svelte:head>
	<title>Elkonor Nyheter</title>
</svelte:head>

<!-- Global loading indicator -->
{#if isNavigating}
	<div class="fixed top-0 left-0 right-0 z-50">
		<div class="progress w-full h-1">
			<div class="progress-bar bg-primary animate-pulse"></div>
		</div>
	</div>
{/if}

<div class="min-h-screen bg-base-100">
	{@render children()}
</div>

<style>
	@keyframes progress {
		0% {
			width: 0%;
		}
		100% {
			width: 100%;
		}
	}

	.progress {
		background-color: rgba(0, 0, 0, 0.1);
	}

	.progress-bar {
		height: 100%;
		animation: progress 2s ease-in-out infinite;
	}
</style>
