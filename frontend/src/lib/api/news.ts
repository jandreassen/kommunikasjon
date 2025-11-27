// src/lib/api/news.ts
// API-lag for nyheter/kommunikasjon

import type { Post, PostStats, GetPostResponse } from '$lib/types';
import { env } from '$env/dynamic/public';
import { markAsRead as markPostAsReadInStore } from '$lib/stores/readStore';
import { toggleReaction, type ReactionType } from '$lib/stores/reactionsStore';

// Default to mock mode if API URL is not configured
const API_BASE_URL = env.PUBLIC_API_BASE_URL || '';
const USE_MOCK = !API_BASE_URL;

// Dev/test company ID (matches backend seed data)
const DEV_COMPANY_ID = '11111111-1111-1111-1111-111111111111';

/**
 * API Error structure matching backend
 */
export interface ApiError {
	error: string;
	message: string;
	details?: any;
}

/**
 * Custom error class for API errors
 */
export class NewsApiError extends Error {
	constructor(
		public statusCode: number,
		public error: string,
		message: string,
		public details?: any
	) {
		super(message);
		this.name = 'NewsApiError';
	}
}

/**
 * Fetches a single post by ID from the backend API
 */
export async function getPostById(
	fetchFn: typeof fetch,
	id: string
): Promise<GetPostResponse> {
	if (USE_MOCK) {
		// Fallback to mock data if API is not configured
		console.warn('API_BASE_URL not configured, using mock data');
		return getMockPostById(id);
	}

	const url = `${API_BASE_URL}/api/news/posts/${id}`;

	try {
		const response = await fetchFn(url, {
			method: 'GET',
			headers: {
				'Content-Type': 'application/json',
				'X-Company-ID': DEV_COMPANY_ID
			}
		});

		if (!response.ok) {
			// Parse error response
			let errorData: ApiError;
			try {
				errorData = await response.json();
			} catch {
				errorData = {
					error: 'UNKNOWN_ERROR',
					message: `HTTP ${response.status}: ${response.statusText}`
				};
			}

			throw new NewsApiError(
				response.status,
				errorData.error,
				errorData.message,
				errorData.details
			);
		}

		const data: GetPostResponse = await response.json();
		return data;
	} catch (error) {
		// Re-throw NewsApiError as-is
		if (error instanceof NewsApiError) {
			throw error;
		}

		// Wrap network/fetch errors
		throw new NewsApiError(
			0,
			'NETWORK_ERROR',
			'Kunne ikke koble til serveren. Sjekk nettverksforbindelsen.',
			error
		);
	}
}

/**
 * Mock implementation for development without backend
 */
async function getMockPostById(id: string): Promise<GetPostResponse> {
	// Simulate network delay
	await delay(300);

	// Import mock data
	const { posts: mockPosts, comments, reactions } = await import('./mock-data');

	// Find the post
	const post = mockPosts.find((p) => p.id === id);
	if (!post) {
		throw new NewsApiError(404, 'NOT_FOUND', 'Post not found');
	}

	// Calculate stats for this post
	const postComments = comments.filter((c) => c.postId === id);
	const postReactions = reactions.filter((r) => r.postId === id);

	return {
		post,
		stats: {
			totalReactions: postReactions.length,
			totalComments: postComments.length,
			totalReads: postReactions.length + 1, // Mock: reactions + 1
			uniqueReaders: Math.max(1, postReactions.length) // Mock: at least 1
		}
	};
}

/**
 * Fetches all posts with metadata (for the feed)
 * Currently uses mock data - will be replaced with real API call later
 */
export async function getPosts(): Promise<PostWithMeta[]> {
	// TODO: Replace with real API call when GET /api/news/posts is integrated
	// For now, use mock data from mock-data.ts
	const { posts, comments, reactions } = await import('./mock-data');

	// Simulate API delay
	await delay(100);

	// Calculate metadata for each post
	const postsWithMeta: PostWithMeta[] = posts.map((post) => {
		const postComments = comments.filter((c) => c.postId === post.id);
		const postReactions = reactions.filter((r) => r.postId === post.id);

		return {
			...post,
			commentCount: postComments.length,
			reactionCount: postReactions.length
		};
	});

	// Sort: pinned first, then newest
	return postsWithMeta.sort((a, b) => {
		if (a.isPinned && !b.isPinned) return -1;
		if (!a.isPinned && b.isPinned) return 1;
		return new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime();
	});
}

/**
 * Helper type for posts with metadata in the feed
 */
export interface PostWithMeta extends Post {
	commentCount: number;
	reactionCount: number;
}

/**
 * Mark a post as read (V1: Local state only)
 *
 * TODO: When backend is ready, this should call:
 * POST /api/news/posts/{id}/read
 * with headers: X-Company-ID, X-User-ID
 *
 * For now, only updates local readStore and persists to localStorage
 */
export function markPostAsRead(postId: string): void {
	// V1: Only update local state
	markPostAsReadInStore(postId);

	// TODO V2: Call backend endpoint when database is ready
	// Example implementation:
	// if (!USE_MOCK) {
	//   const url = `${API_BASE_URL}/api/news/posts/${postId}/read`;
	//   await fetch(url, {
	//     method: 'POST',
	//     headers: {
	//       'X-Company-ID': DEV_COMPANY_ID,
	//       'X-User-ID': '<user-uuid>' // TODO: Get from auth context
	//     }
	//   });
	// }
}

/**
 * Toggle a reaction on a post (V1: Local state only)
 *
 * Reactions are toggled: if user already has the reaction, it's removed. Otherwise, it's added.
 *
 * TODO: When backend is ready, this should call:
 * POST /api/news/posts/{id}/reactions (to add)
 * DELETE /api/news/reactions/{reactionId} (to remove)
 * with headers: X-Company-ID, X-User-ID
 *
 * For now, only updates local reactionsStore and persists to localStorage
 */
export function togglePostReaction(postId: string, type: ReactionType): void {
	// V1: Only update local state
	const wasAdded = toggleReaction(postId, type);

	// TODO V2: Call backend endpoint when database is ready
	// Example implementation:
	// if (!USE_MOCK) {
	//   if (wasAdded) {
	//     // Add reaction
	//     const url = `${API_BASE_URL}/api/news/posts/${postId}/reactions`;
	//     await fetch(url, {
	//       method: 'POST',
	//       headers: {
	//         'Content-Type': 'application/json',
	//         'X-Company-ID': DEV_COMPANY_ID,
	//         'X-User-ID': '<user-uuid>'
	//       },
	//       body: JSON.stringify({ type })
	//     });
	//   } else {
	//     // Remove reaction
	//     const url = `${API_BASE_URL}/api/news/reactions/${reactionId}`;
	//     await fetch(url, {
	//       method: 'DELETE',
	//       headers: {
	//         'X-Company-ID': DEV_COMPANY_ID,
	//         'X-User-ID': '<user-uuid>'
	//       }
	//     });
	//   }
	// }
}

// Helper function for simulating API delay
function delay(ms: number): Promise<void> {
	return new Promise((resolve) => setTimeout(resolve, ms));
}
