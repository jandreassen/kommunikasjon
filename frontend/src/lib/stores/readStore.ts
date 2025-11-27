// src/lib/stores/readStore.ts
// Store for å tracke leste/uleste nyheter lokalt (V1)
// Bruker localStorage for persistens mellom sesjoner

import { writable } from 'svelte/store';
import { browser } from '$app/environment';

const STORAGE_KEY = 'news_read_state';

// Read state: Map fra postId til boolean (true = lest)
type ReadState = Record<string, boolean>;

// Load initial state from localStorage (browser only)
function loadInitialState(): ReadState {
	if (browser) {
		const stored = localStorage.getItem(STORAGE_KEY);
		if (stored) {
			try {
				return JSON.parse(stored);
			} catch (error) {
				console.error('Failed to parse read state from localStorage:', error);
				return {};
			}
		}
	}
	return {};
}

// Create writable store
const { subscribe, update } = writable<ReadState>(loadInitialState());

/**
 * Check if a post has been read
 */
export function hasRead(postId: string): boolean {
	let state: ReadState = {};
	subscribe((value) => {
		state = value;
	})();
	return state[postId] === true;
}

/**
 * Mark a post as read
 * Updates state and persists to localStorage
 */
export function markAsRead(postId: string): void {
	update((state) => {
		const newState = { ...state, [postId]: true };

		// Persist to localStorage (browser only)
		if (browser) {
			try {
				localStorage.setItem(STORAGE_KEY, JSON.stringify(newState));
			} catch (error) {
				console.error('Failed to save read state to localStorage:', error);
			}
		}

		return newState;
	});
}

/**
 * Clear all read state (for debugging/reset)
 */
export function clearAll(): void {
	update(() => {
		if (browser) {
			localStorage.removeItem(STORAGE_KEY);
		}
		return {};
	});
}

// Export store for reactive access
export const readStore = { subscribe, hasRead, markAsRead, clearAll };
