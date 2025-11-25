// Comment-typer basert på API_DESIGN.md

export interface Comment {
  id: string;
  postId: string;
  authorId: string;
  authorName?: string;
  content: string;
  createdAt: string;
}

export interface CreateCommentRequest {
  content: string;
}
