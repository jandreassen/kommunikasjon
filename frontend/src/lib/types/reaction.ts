// Reaction-typer basert på API_DESIGN.md

export type ReactionType = 'like' | 'love' | 'seen';

export interface Reaction {
  id: string;
  postId: string;
  userId: string;
  type: ReactionType;
  createdAt: string;
}

export interface AddReactionRequest {
  type: ReactionType;
}
