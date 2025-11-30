// src/routes/+page.ts
import { getPosts } from '$lib/api/news';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch }) => {
	const { posts, usingMockData } = await getPosts(fetch);

	return {
		posts,
		usingMockData
	};
};
