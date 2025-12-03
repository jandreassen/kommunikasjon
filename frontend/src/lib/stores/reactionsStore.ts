// src/lib/stores/reactionsStore.ts
// Store for å tracke brukerens reaksjoner lokalt (V1)
// Bruker localStorage for persistens mellom sesjoner

import { writable } from 'svelte/store';
import { browser } from '$app/environment';

const STORAGE_KEY = 'news_reactions_state';

// Reaction types matching API_DESIGN.md
export type ReactionType = 'like' | 'love' | 'seen';

// Reaction state: Map fra postId til array av reaksjonstyper brukeren har gitt
type ReactionsState = Record<string, ReactionType[]>;

// Load initial state from localStorage (browser only)
function loadInitialState(): ReactionsState {
	if (browser) {
		const stored = localStorage.getItem(STORAGE_KEY);
		if (stored) {
			try {
				return JSON.parse(stored);
			} catch (error) {
				console.error('Failed to parse reactions state from localStorage:', error);
				return {};
			}
		}
	}
	return {};
}

// Persist state to localStorage
function persistState(state: ReactionsState): void {
	if (browser) {
		try {
			localStorage.setItem(STORAGE_KEY, JSON.stringify(state));
		} catch (error) {
			console.error('Failed to save reactions state to localStorage:', error);
		}
	}
}

// Create writable store and export it directly for reactive $reactionsStore access
export const reactionsStore = writable<ReactionsState>(loadInitialState());

/**
 * Toggle a reaction (add if not present, remove if present)
 * Returns the new state (true = added, false = removed)
 */
export function toggleReaction(postId: string, type: ReactionType): boolean {
	let wasAdded = false;

	reactionsStore.update((state) => {
		const newState = { ...state };
		const reactions = newState[postId] || [];

		if (reactions.includes(type)) {
			// Remove reaction
			newState[postId] = reactions.filter((r) => r !== type);
			wasAdded = false;
		} else {
			// Add reaction
			newState[postId] = [...reactions, type];
			wasAdded = true;
		}

		persistState(newState);
		return newState;
	});

	return wasAdded;
}

/**
 * Clear all reactions (for debugging/reset)
 */
export function clearAllReactions(): void {
	reactionsStore.update(() => {
		if (browser) {
			localStorage.removeItem(STORAGE_KEY);
		}
		return {};
	});
}
