// Post-relaterte typer basert på API_DESIGN.md

export type PostPriority = 'normal' | 'important' | 'critical';

export interface Post {
  id: string;
  title: string;
  summary: string;
  content: string;
  category: string;
  authorId: string;
  authorName?: string;
  createdAt: string;
  updatedAt: string;
  priority: PostPriority;
  segmentIds: string[];
  isPinned: boolean;
}

export interface PostListItem extends Post {
  totalReactions: number;
  totalComments: number;
  totalReads: number;
  hasUserRead?: boolean;
}

export interface CreatePostRequest {
  title: string;
  summary: string;
  content: string;
  category: string;
  priority: PostPriority;
  segmentIds: string[];
  isPinned?: boolean;
}

export interface UpdatePostRequest {
  title?: string;
  summary?: string;
  content?: string;
  category?: string;
  priority?: PostPriority;
  segmentIds?: string[];
  isPinned?: boolean;
}

// Response types matching backend API

export interface PostStats {
  totalReactions: number;
  totalComments: number;
  totalReads: number;
  uniqueReaders: number;
}

export interface GetPostResponse {
  post: Post;
  stats: PostStats;
}
