// src/lib/api/news.ts
// API-lag for nyheter/kommunikasjon
// Bruker mock-data nå, men kan enkelt byttes til fetch senere

import type { Post, Comment, Reaction } from '$lib/types';
import { posts, comments, reactions } from './mock-data';

/**
 * Henter alle posts med metadata (kommentarer, reaksjoner)
 */
export async function getPosts(): Promise<PostWithMeta[]> {
	// Simuler API-forsinkelse
	await delay(100);

	// Beregn metadata for hver post
	const postsWithMeta = posts.map((post) => {
		const postComments = comments.filter((c) => c.postId === post.id);
		const postReactions = reactions.filter((r) => r.postId === post.id);

		return {
			...post,
			commentCount: postComments.length,
			reactionCount: postReactions.length
		};
	});

	// Sorter: pinned først, deretter nyeste
	return postsWithMeta.sort((a, b) => {
		if (a.isPinned && !b.isPinned) return -1;
		if (!a.isPinned && b.isPinned) return 1;
		return new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime();
	});

	// TODO: Når backend er klar, bytt til:
	// const response = await fetch('/api/news');
	// if (!response.ok) throw new Error('Failed to fetch posts');
	// return response.json();
}

/**
 * Henter en enkelt post med metadata
 */
export async function getPostById(id: string): Promise<PostDetail | null> {
	// Simuler API-forsinkelse
	await delay(100);

	const post = posts.find((p) => p.id === id);
	if (!post) return null;

	const postComments = comments.filter((c) => c.postId === id);
	const postReactions = reactions.filter((r) => r.postId === id);

	return {
		...post,
		comments: postComments,
		reactions: postReactions
	};

	// TODO: Når backend er klar, bytt til:
	// const response = await fetch(`/api/news/${id}`);
	// if (!response.ok) {
	//   if (response.status === 404) return null;
	//   throw new Error('Failed to fetch post');
	// }
	// return response.json();
}

/**
 * Henter kommentarer for en post
 */
export async function getCommentsByPostId(postId: string): Promise<Comment[]> {
	await delay(50);
	return comments.filter((c) => c.postId === postId);

	// TODO: Når backend er klar, bytt til:
	// const response = await fetch(`/api/news/${postId}/comments`);
	// if (!response.ok) throw new Error('Failed to fetch comments');
	// return response.json();
}

/**
 * Henter reaksjoner for en post
 */
export async function getReactionsByPostId(postId: string): Promise<Reaction[]> {
	await delay(50);
	return reactions.filter((r) => r.postId === postId);

	// TODO: Når backend er klar, bytt til:
	// const response = await fetch(`/api/news/${postId}/reactions`);
	// if (!response.ok) throw new Error('Failed to fetch reactions');
	// return response.json();
}

// Helper types
export interface PostWithMeta extends Post {
	commentCount: number;
	reactionCount: number;
}

export interface PostDetail extends Post {
	comments: Comment[];
	reactions: Reaction[];
}

// Helper function for simulating API delay
function delay(ms: number): Promise<void> {
	return new Promise((resolve) => setTimeout(resolve, ms));
}
