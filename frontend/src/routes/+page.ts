// src/routes/+page.ts
import { getPosts } from '$lib/api/news';
import type { PageLoad } from './$types';

export const load: PageLoad = async () => {
	const posts = await getPosts();

	return {
		posts
	};
};
