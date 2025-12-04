// src/lib/api/news.ts
// API-lag for nyheter/kommunikasjon

import type { Post, PostStats, GetPostResponse, Comment } from '$lib/types';
import { env } from '$env/dynamic/public';
import { markAsRead as markPostAsReadInStore } from '$lib/stores/readStore';
import { toggleReaction, type ReactionType } from '$lib/stores/reactionsStore';

// Default to mock mode if API URL is not configured
const API_BASE_URL = env.PUBLIC_API_BASE_URL || '';
const USE_MOCK = !API_BASE_URL;

// Dev/test company ID and user ID (matches backend seed data)
const DEV_COMPANY_ID = '11111111-1111-1111-1111-111111111111';
const DEV_USER_ID = '20000000-0000-0000-0000-000000000001'; // Test user UUID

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
 * Tries backend first, falls back to mock data on error
 */
export async function getPostById(
	fetchFn: typeof fetch,
	id: string
): Promise<GetPostResponse> {
	// Try backend API if configured
	if (API_BASE_URL) {
		try {
			const url = `${API_BASE_URL}/api/news/posts/${id}`;
			const response = await fetchFn(url, {
				method: 'GET',
				headers: {
					'Content-Type': 'application/json',
					'X-Company-ID': DEV_COMPANY_ID
				}
			});

			if (response.ok) {
				const data: GetPostResponse = await response.json();
				return data;
			} else {
				console.warn(`Backend returned ${response.status} for post ${id}, falling back to mock data`);
			}
		} catch (error) {
			console.warn(`Failed to fetch post ${id} from backend, falling back to mock data:`, error);
		}
	}

	// Fallback to mock data
	return getMockPostById(id);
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
 * Tries backend API first, falls back to mock data on error
 */
export async function getPosts(fetchFn: typeof fetch = fetch): Promise<PostsResponse> {
	// Try backend API if configured
	if (API_BASE_URL) {
		try {
			const url = `${API_BASE_URL}/api/news/posts`;
			const response = await fetchFn(url, {
				method: 'GET',
				headers: {
					'Content-Type': 'application/json',
					'X-Company-ID': DEV_COMPANY_ID
				}
			});

			if (response.ok) {
				const data = await response.json();
				// Backend returns posts with metadata already included
				return {
					posts: (data.items || data.posts || data).map((post: any) => ({
					...post,
					commentCount: post.totalComments ?? post.commentCount ?? 0,
					reactionCount: post.totalReactions ?? post.reactionCount ?? 0
				})),
					usingMockData: false
				};
			} else {
				console.warn(`Backend returned ${response.status}, falling back to mock data`);
			}
		} catch (error) {
			console.warn('Failed to fetch from backend, falling back to mock data:', error);
		}
	}

	// Fallback to mock data
	return {
		posts: await getMockPosts(),
		usingMockData: true
	};
}

/**
 * Response type for getPosts with metadata about data source
 */
export interface PostsResponse {
	posts: PostWithMeta[];
	usingMockData: boolean;
}

/**
 * Get mock posts with metadata
 */
async function getMockPosts(): Promise<PostWithMeta[]> {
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
 * V1: Only updates local readStore and persists to localStorage
 * TODO V2: Integrate with backend endpoint POST /api/news/posts/{id}/read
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
 * Toggle a reaction on a post (V2: Backend with localStorage fallback)
 *
 * Reactions are toggled: if user already has the reaction, it's removed. Otherwise, it's added.
 * - Tries backend API first when available
 * - Falls back to localStorage if backend fails or is not configured
 *
 * @returns Promise that resolves when reaction is toggled
 */
export async function togglePostReaction(postId: string, type: ReactionType): Promise<void> {
	// Optimistically update local state first for instant UI feedback
	const wasAdded = toggleReaction(postId, type);

	// Try backend API if configured
	if (API_BASE_URL) {
		try {
			if (wasAdded) {
				// Add reaction via backend
				const url = `${API_BASE_URL}/api/news/posts/${postId}/reactions`;
				const response = await fetch(url, {
					method: 'POST',
					headers: {
						'Content-Type': 'application/json',
						'X-Company-ID': DEV_COMPANY_ID,
						'X-User-ID': DEV_USER_ID
					},
					body: JSON.stringify({ type })
				});

				if (!response.ok) {
					console.warn(`Backend failed to add reaction: ${response.status}`);
					// Keep local state since we already updated optimistically
				}
			} else {
				// Remove reaction via backend
				// Note: We need reaction ID from backend to delete
				// For now, we'll use an alternative endpoint pattern
				const url = `${API_BASE_URL}/api/news/posts/${postId}/reactions/${type}`;
				const response = await fetch(url, {
					method: 'DELETE',
					headers: {
						'X-Company-ID': DEV_COMPANY_ID,
						'X-User-ID': DEV_USER_ID
					}
				});

				if (!response.ok) {
					console.warn(`Backend failed to remove reaction: ${response.status}`);
					// Keep local state since we already updated optimistically
				}
			}
		} catch (error) {
			console.warn('Failed to sync reaction with backend, using local state only:', error);
			// Keep local state - optimistic update already applied
		}
	}

	// If no backend configured, local state (already updated) is the source of truth
}

/**
 * Get comments for a post
 * V2: Calls backend GET /api/news/posts/{id}/comments with fallback to mock
 */
export async function getComments(postId: string): Promise<Comment[]> {
	// Try backend API if configured
	if (API_BASE_URL) {
		try {
			const response = await fetch(`${API_BASE_URL}/api/news/posts/${postId}/comments`, {
				headers: {
					'X-Company-ID': DEV_COMPANY_ID,
					'X-User-ID': DEV_USER_ID
				}
			});

			if (!response.ok) {
				throw new Error(`HTTP ${response.status}`);
			}

			const data = await response.json();
			return data.items || data.comments || [];
		} catch (error) {
			console.warn('Backend failed, using mock comments:', error);
			// Fall through to mock data
		}
	}

	// Fallback to mock data
	await delay(200);
	const { comments } = await import('./mock-data');
	return comments
		.filter((c) => c.postId === postId)
		.sort((a, b) => new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime());
}

/**
 * Post a new comment
 * V2: Calls backend POST /api/news/posts/{id}/comments with fallback to mock
 */
export async function postComment(postId: string, content: string): Promise<Comment> {
	// Try backend API if configured
	if (API_BASE_URL) {
		try {
			const response = await fetch(`${API_BASE_URL}/api/news/posts/${postId}/comments`, {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					'X-Company-ID': DEV_COMPANY_ID,
					'X-User-ID': DEV_USER_ID
				},
				body: JSON.stringify({ content })
			});

			if (!response.ok) {
				const errorData = await response.json().catch(() => ({}));
				throw new NewsApiError(
					response.status,
					errorData.error || 'REQUEST_FAILED',
					errorData.message || 'Kunne ikke legge til kommentar'
				);
			}

			const data = await response.json();
			return data.comment;
		} catch (error) {
			if (error instanceof NewsApiError) {
				throw error;
			}
			console.warn('Backend failed, using mock comment:', error);
			// Fall through to mock data
		}
	}

	// Fallback to mock data
	await delay(300);
	const newComment: Comment = {
		id: `comment-${Date.now()}`,
		postId,
		authorId: DEV_USER_ID,
		authorName: 'Deg', // Mock current user
		content,
		createdAt: new Date().toISOString()
	};

	const { comments } = await import('./mock-data');
	comments.push(newComment);

	return newComment;
}

/**
 * Delete a comment
 * V2: Calls backend DELETE /api/news/comments/{commentId} with fallback to mock
 */
export async function deleteComment(commentId: string): Promise<boolean> {
	// Try backend API if configured
	if (API_BASE_URL) {
		try {
			const response = await fetch(`${API_BASE_URL}/api/news/comments/${commentId}`, {
				method: 'DELETE',
				headers: {
					'X-Company-ID': DEV_COMPANY_ID,
					'X-User-ID': DEV_USER_ID
				}
			});

			if (!response.ok) {
				throw new Error(`HTTP ${response.status}`);
			}

			return true;
		} catch (error) {
			console.warn('Backend failed, using mock deletion:', error);
			// Fall through to mock data
		}
	}

	// Fallback to mock data
	await delay(200);
	const { comments } = await import('./mock-data');
	const index = comments.findIndex((c) => c.id === commentId);
	if (index !== -1) {
		comments.splice(index, 1);
		return true;
	}

	return false;
}

/**
 * Create a new post (Admin)
 * V2: Calls backend POST /api/news/posts
 */
export async function createPost(data: CreatePostRequest): Promise<Post> {
	const url = `${API_BASE_URL}/api/news/posts`;

	// Backend expects contentMarkdown (markdown source)
	// Backend will convert it to HTML and populate content + contentHtml fields
	const payload = {
		title: data.title,
		summary: data.summary,
		content: data.contentMarkdown, // Backend still validates 'content' field
		contentMarkdown: data.contentMarkdown, // Primary field for markdown input
		category: data.category,
		priority: data.priority,
		segmentIds: data.segmentIds,
		isPinned: data.isPinned ?? false
	};

	console.log('[createPost] Sending POST to:', url);
	console.log('[createPost] Payload:', payload);

	try {
		const response = await fetch(url, {
			method: 'POST',
			headers: {
				'Content-Type': 'application/json',
				'X-Company-ID': DEV_COMPANY_ID,
				'X-User-ID': DEV_USER_ID
			},
			body: JSON.stringify(payload)
		});

		console.log('[createPost] Response status:', response.status);

		if (!response.ok) {
			const errorText = await response.text();
			console.error('[createPost] Error response:', errorText);

			try {
				const error: ApiError = JSON.parse(errorText);
				throw new NewsApiError(response.status, error.error, error.message, error.details);
			} catch {
				throw new NewsApiError(response.status, 'UNKNOWN_ERROR', errorText || 'Failed to create post');
			}
		}

		const result = await response.json();
		console.log('[createPost] Success:', result);
		return result.post;
	} catch (err) {
		console.error('[createPost] Exception:', err);
		throw err;
	}
}

export interface CreatePostRequest {
	title: string;
	summary: string;
	contentMarkdown: string; // Markdown source text
	category: string;
	priority: 'normal' | 'important' | 'critical';
	segmentIds: string[];
	isPinned?: boolean;
}

/**
 * Update an existing post (Admin)
 * V2: Calls backend PATCH /api/news/posts/:id with fallback to mock
 */
export async function updatePost(postId: string, data: UpdatePostRequest): Promise<Post> {
	// Try backend API if configured
	if (API_BASE_URL) {
		try {
			const url = `${API_BASE_URL}/api/news/posts/${postId}`;

			// Build payload - send contentMarkdown if provided
			const payload: any = {
				title: data.title,
				summary: data.summary,
				category: data.category,
				priority: data.priority,
				segmentIds: data.segmentIds,
				isPinned: data.isPinned
			};

			// If markdown content is provided, send it as contentMarkdown
			if (data.contentMarkdown !== undefined) {
				payload.contentMarkdown = data.contentMarkdown;
			}

			console.log('[updatePost] Sending PATCH to:', url);
			console.log('[updatePost] Payload:', payload);

			const response = await fetch(url, {
				method: 'PATCH',
				headers: {
					'Content-Type': 'application/json',
					'X-Company-ID': DEV_COMPANY_ID,
					'X-User-ID': DEV_USER_ID
				},
				body: JSON.stringify(payload)
			});

			if (!response.ok) {
				const errorText = await response.text();
				console.error('[updatePost] Error response:', errorText);

				try {
					const error: ApiError = JSON.parse(errorText);
					throw new NewsApiError(response.status, error.error, error.message, error.details);
				} catch {
					throw new NewsApiError(
						response.status,
						'UPDATE_ERROR',
						errorText || 'Failed to update post'
					);
				}
			}

			const result = await response.json();
			console.log('[updatePost] Success:', result);
			return result.post;
		} catch (err) {
			console.error('[updatePost] Exception:', err);
			throw err;
		}
	}

	// Fallback to mock data
	await delay(400);
	const { posts } = await import('./mock-data');
	const index = posts.findIndex((p) => p.id === postId);

	if (index === -1) {
		throw new NewsApiError(404, 'NOT_FOUND', 'Post not found');
	}

	const updatedPost: Post = {
		...posts[index],
		...data,
		updatedAt: new Date().toISOString()
	};

	posts[index] = updatedPost;
	return updatedPost;
}

export interface UpdatePostRequest {
	title?: string;
	summary?: string;
	contentMarkdown?: string; // Markdown source text
	category?: string;
	priority?: 'normal' | 'important' | 'critical';
	segmentIds?: string[];
	isPinned?: boolean;
}

/**
 * Delete a post (Admin)
 * V2: Calls backend DELETE /api/news/posts/:id with fallback to mock
 */
export async function deletePost(postId: string): Promise<boolean> {
	// Try backend API if configured
	if (API_BASE_URL) {
		try {
			const url = `${API_BASE_URL}/api/news/posts/${postId}`;

			console.log('[deletePost] Sending DELETE to:', url);

			const response = await fetch(url, {
				method: 'DELETE',
				headers: {
					'X-Company-ID': DEV_COMPANY_ID,
					'X-User-ID': DEV_USER_ID
				}
			});

			if (!response.ok) {
				const errorText = await response.text();
				console.error('[deletePost] Error response:', errorText);

				try {
					const error: ApiError = JSON.parse(errorText);
					throw new NewsApiError(response.status, error.error, error.message, error.details);
				} catch {
					throw new NewsApiError(
						response.status,
						'DELETE_ERROR',
						errorText || 'Failed to delete post'
					);
				}
			}

			console.log('[deletePost] Success');
			return true;
		} catch (err) {
			console.error('[deletePost] Exception:', err);
			throw err;
		}
	}

	// Fallback to mock data
	await delay(300);
	const { posts, comments, reactions } = await import('./mock-data');
	const postIndex = posts.findIndex((p) => p.id === postId);

	if (postIndex === -1) {
		return false;
	}

	// Remove post
	posts.splice(postIndex, 1);

	// Also remove associated comments and reactions
	const commentIndices = comments
		.map((c, i) => (c.postId === postId ? i : -1))
		.filter((i) => i !== -1)
		.reverse();
	commentIndices.forEach((i) => comments.splice(i, 1));

	const reactionIndices = reactions
		.map((r, i) => (r.postId === postId ? i : -1))
		.filter((i) => i !== -1)
		.reverse();
	reactionIndices.forEach((i) => reactions.splice(i, 1));

	return true;
}

// Helper function for simulating API delay
function delay(ms: number): Promise<void> {
	return new Promise((resolve) => setTimeout(resolve, ms));
}
