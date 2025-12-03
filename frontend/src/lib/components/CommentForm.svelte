<!-- src/lib/components/CommentForm.svelte -->
<!-- Form for å legge inn ny kommentar -->
<script lang="ts">
	import { Send, Loader2 } from 'lucide-svelte';

	interface Props {
		onSubmit: (content: string) => Promise<void> | void;
		disabled?: boolean;
		placeholder?: string;
	}

	let { onSubmit, disabled = false, placeholder = 'Skriv en kommentar...' }: Props = $props();

	let content = $state('');
	let submitting = $state(false);
	let error = $state('');

	const MIN_LENGTH = 1;
	const MAX_LENGTH = 2000;

	const isValid = $derived(content.trim().length >= MIN_LENGTH && content.length <= MAX_LENGTH);
	const charactersLeft = $derived(MAX_LENGTH - content.length);

	async function handleSubmit(e: Event) {
		e.preventDefault();

		// Validate
		if (!isValid) {
			error = content.length > MAX_LENGTH
				? `Kommentaren kan ikke være lengre enn ${MAX_LENGTH} tegn`
				: 'Kommentaren kan ikke være tom';
			return;
		}

		error = '';
		submitting = true;

		try {
			await onSubmit(content.trim());
			// Clear form on success
			content = '';
		} catch (err) {
			error = err instanceof Error ? err.message : 'Kunne ikke legge til kommentar';
		} finally {
			submitting = false;
		}
	}

	function handleInput() {
		// Clear error on input
		if (error) {
			error = '';
		}
	}
</script>

<form onsubmit={handleSubmit} class="space-y-3">
	<!-- Textarea -->
	<div class="form-control">
		<textarea
			bind:value={content}
			oninput={handleInput}
			{placeholder}
			disabled={disabled || submitting}
			class="textarea textarea-bordered w-full min-h-[80px] resize-none focus:textarea-primary"
			class:textarea-error={error}
			maxlength={MAX_LENGTH}
			aria-label="Kommentar"
		></textarea>

		<!-- Character count and error -->
		<div class="flex items-center justify-between mt-1">
			{#if error}
				<label class="label py-0">
					<span class="label-text-alt text-error">{error}</span>
				</label>
			{:else}
				<div></div>
			{/if}

			{#if content.length > 0}
				<label class="label py-0">
					<span
						class="label-text-alt {charactersLeft < 100 ? 'text-warning' : 'text-base-content/50'}"
					>
						{charactersLeft} tegn igjen
					</span>
				</label>
			{/if}
		</div>
	</div>

	<!-- Submit button -->
	<div class="flex justify-end">
		<button
			type="submit"
			disabled={!isValid || disabled || submitting}
			class="btn btn-primary btn-sm gap-2"
		>
			{#if submitting}
				<Loader2 size={16} class="animate-spin" />
				Sender...
			{:else}
				<Send size={16} />
				Send kommentar
			{/if}
		</button>
	</div>
</form>
