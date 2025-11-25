// src/routes/posts/[id]/+page.ts
import { getPostById } from '$lib/api/news';
import { error } from '@sveltejs/kit';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ params }) => {
	const post = await getPostById(params.id);

	if (!post) {
		throw error(404, 'Post ikke funnet');
	}

	return {
		post
	};
};
