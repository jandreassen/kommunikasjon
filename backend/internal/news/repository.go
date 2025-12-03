package news

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	appMiddleware "kommunikasjon/internal/middleware"
)

// queryable is an interface that can be either *sql.DB or *sql.Tx
type queryable interface {
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
}

// Repository handles database operations for news module
type Repository struct {
	db *sql.DB
}

// NewRepository creates a new news repository
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// getQueryable returns the transaction from context if available, otherwise the db connection
func (r *Repository) getQueryable(ctx context.Context) queryable {
	if tx, ok := appMiddleware.GetTx(ctx); ok {
		return tx
	}
	return r.db
}

// GetPosts retrieves posts with filtering and pagination
// Aggregates metadata (comments, reactions, reads) as per BACKEND_DESIGN.md
func (r *Repository) GetPosts(ctx context.Context, filters PostFilters) ([]PostListItem, int, error) {
	// Build WHERE clause based on filters
	whereClauses := []string{"1=1"} // Always true, simplifies building
	args := []interface{}{}
	argPos := 1

	if filters.Category != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("p.category = $%d", argPos))
		args = append(args, filters.Category)
		argPos++
	}

	if filters.Priority != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("p.priority = $%d", argPos))
		args = append(args, filters.Priority)
		argPos++
	}

	if filters.Search != "" {
		// Full-text search: title, summary, or content
		searchPattern := "%" + filters.Search + "%"
		whereClauses = append(whereClauses,
			fmt.Sprintf("(p.title ILIKE $%d OR p.summary ILIKE $%d OR p.content ILIKE $%d)", argPos, argPos, argPos))
		args = append(args, searchPattern)
		argPos++
	}

	whereClause := strings.Join(whereClauses, " AND ")

	// First, get total count for pagination
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM news_posts p
		WHERE %s
	`, whereClause)

	q := r.getQueryable(ctx)

	var totalCount int
	err := q.QueryRowContext(ctx, countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count posts: %w", err)
	}

	// Calculate pagination
	if filters.Page < 1 {
		filters.Page = 1
	}
	if filters.PageSize < 1 {
		filters.PageSize = 20
	}
	if filters.PageSize > 100 {
		filters.PageSize = 100
	}

	offset := (filters.Page - 1) * filters.PageSize
	limit := filters.PageSize

	// Main query with aggregated metadata
	// TODO: Consider caching aggregated counts for performance optimization
	query := fmt.Sprintf(`
		SELECT
			p.id,
			p.title,
			p.summary,
			p.content,
			p.content_markdown,
			p.content_html,
			p.category,
			p.author_id,
			p.author_name,
			p.created_at,
			p.updated_at,
			p.priority,
			p.is_pinned,
			COALESCE(comment_counts.count, 0) AS total_comments,
			COALESCE(reaction_counts.count, 0) AS total_reactions,
			COALESCE(read_counts.total_reads, 0) AS total_reads
		FROM news_posts p
		LEFT JOIN (
			SELECT post_id, COUNT(*) as count
			FROM news_comments
			GROUP BY post_id
		) comment_counts ON comment_counts.post_id = p.id
		LEFT JOIN (
			SELECT post_id, COUNT(*) as count
			FROM news_reactions
			GROUP BY post_id
		) reaction_counts ON reaction_counts.post_id = p.id
		LEFT JOIN (
			SELECT post_id, COUNT(*) as total_reads
			FROM news_read_receipts
			GROUP BY post_id
		) read_counts ON read_counts.post_id = p.id
		WHERE %s
		ORDER BY p.is_pinned DESC, p.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argPos, argPos+1)

	args = append(args, limit, offset)

	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query posts: %w", err)
	}
	defer rows.Close()

	var posts []PostListItem
	for rows.Next() {
		var item PostListItem
		err := rows.Scan(
			&item.ID,
			&item.Title,
			&item.Summary,
			&item.Content,
			&item.ContentMarkdown,
			&item.ContentHTML,
			&item.Category,
			&item.AuthorID,
			&item.AuthorName,
			&item.CreatedAt,
			&item.UpdatedAt,
			&item.Priority,
			&item.IsPinned,
			&item.TotalComments,
			&item.TotalReactions,
			&item.TotalReads,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan post: %w", err)
		}

		posts = append(posts, item)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating posts: %w", err)
	}

	// Close rows before fetching segment IDs (can't have multiple active queries on same transaction)
	rows.Close()

	// Now fetch segment IDs for each post
	for i := range posts {
		segmentIDs, err := r.getSegmentIDsForPost(ctx, posts[i].ID)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to fetch segment IDs for post %s: %w", posts[i].ID, err)
		}
		posts[i].SegmentIDs = segmentIDs
	}

	return posts, totalCount, nil
}

// getSegmentIDsForPost retrieves segment IDs associated with a post
func (r *Repository) getSegmentIDsForPost(ctx context.Context, postID string) ([]string, error) {
	q := r.getQueryable(ctx)

	query := `
		SELECT segment_id
		FROM news_post_segments
		WHERE post_id = $1
	`

	rows, err := q.QueryContext(ctx, query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var segmentIDs []string
	for rows.Next() {
		var segmentID string
		if err := rows.Scan(&segmentID); err != nil {
			return nil, err
		}
		segmentIDs = append(segmentIDs, segmentID)
	}

	return segmentIDs, rows.Err()
}

// GetPostByID retrieves a single post by ID with aggregated statistics
// Returns sql.ErrNoRows if the post is not found or doesn't belong to the company
func (r *Repository) GetPostByID(ctx context.Context, postID string) (*GetPostResponse, error) {
	q := r.getQueryable(ctx)

	// Query for post with aggregated stats
	// RLS will automatically filter by company_id set in the session
	query := `
		SELECT
			p.id,
			p.title,
			p.summary,
			p.content,
			p.content_markdown,
			p.content_html,
			p.category,
			p.author_id,
			p.author_name,
			p.created_at,
			p.updated_at,
			p.priority,
			p.is_pinned,
			COALESCE(comment_counts.count, 0) AS total_comments,
			COALESCE(reaction_counts.count, 0) AS total_reactions,
			COALESCE(read_counts.total_reads, 0) AS total_reads,
			COALESCE(read_counts.unique_readers, 0) AS unique_readers
		FROM news_posts p
		LEFT JOIN (
			SELECT post_id, COUNT(*) as count
			FROM news_comments
			GROUP BY post_id
		) comment_counts ON comment_counts.post_id = p.id
		LEFT JOIN (
			SELECT post_id, COUNT(*) as count
			FROM news_reactions
			GROUP BY post_id
		) reaction_counts ON reaction_counts.post_id = p.id
		LEFT JOIN (
			SELECT
				post_id,
				COUNT(*) as total_reads,
				COUNT(DISTINCT user_id) as unique_readers
			FROM news_read_receipts
			GROUP BY post_id
		) read_counts ON read_counts.post_id = p.id
		WHERE p.id = $1
	`

	var post Post
	var stats PostStats

	err := q.QueryRowContext(ctx, query, postID).Scan(
		&post.ID,
		&post.Title,
		&post.Summary,
		&post.Content,
		&post.ContentMarkdown,
		&post.ContentHTML,
		&post.Category,
		&post.AuthorID,
		&post.AuthorName,
		&post.CreatedAt,
		&post.UpdatedAt,
		&post.Priority,
		&post.IsPinned,
		&stats.TotalComments,
		&stats.TotalReactions,
		&stats.TotalReads,
		&stats.UniqueReaders,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, fmt.Errorf("failed to query post: %w", err)
	}

	// Fetch segment IDs for this post
	segmentIDs, err := r.getSegmentIDsForPost(ctx, post.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch segment IDs for post %s: %w", post.ID, err)
	}
	post.SegmentIDs = segmentIDs

	return &GetPostResponse{
		Post:  post,
		Stats: stats,
	}, nil
}

// ValidateUUID checks if a string is a valid UUID
func ValidateUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}

// MarkPostAsRead creates a read receipt for a post (idempotent)
// Uses INSERT ... ON CONFLICT DO NOTHING for simplicity (V1)
// Returns nil on success, error on failure
func (r *Repository) MarkPostAsRead(ctx context.Context, postID, userID, companyID string) error {
	q := r.getQueryable(ctx)

	query := `
		INSERT INTO news_read_receipts (post_id, user_id, company_id, created_at)
		VALUES ($1, $2, $3, now())
		ON CONFLICT (company_id, post_id, user_id) DO NOTHING
	`

	_, err := q.ExecContext(ctx, query, postID, userID, companyID)
	if err != nil {
		return fmt.Errorf("failed to mark post as read: %w", err)
	}

	return nil
}

// GetComments retrieves all comments for a post, sorted by creation time
func (r *Repository) GetComments(ctx context.Context, postID string) ([]Comment, error) {
	q := r.getQueryable(ctx)

	query := `
		SELECT id, post_id, author_id, author_name, content, created_at
		FROM news_comments
		WHERE post_id = $1
		ORDER BY created_at ASC
	`

	rows, err := q.QueryContext(ctx, query, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to query comments: %w", err)
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var comment Comment
		err := rows.Scan(
			&comment.ID,
			&comment.PostID,
			&comment.AuthorID,
			&comment.AuthorName,
			&comment.Content,
			&comment.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan comment: %w", err)
		}
		comments = append(comments, comment)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating comments: %w", err)
	}

	return comments, nil
}

// CreateComment creates a new comment on a post
func (r *Repository) CreateComment(ctx context.Context, postID, authorID, authorName, content, companyID string) (*Comment, error) {
	q := r.getQueryable(ctx)

	// Verify that the post exists and belongs to the company (RLS will handle this)
	var postExists bool
	err := q.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM news_posts WHERE id = $1)", postID).Scan(&postExists)
	if err != nil {
		return nil, fmt.Errorf("failed to check post existence: %w", err)
	}
	if !postExists {
		return nil, sql.ErrNoRows // Post not found or access denied by RLS
	}

	query := `
		INSERT INTO news_comments (post_id, author_id, author_name, content, company_id, created_at)
		VALUES ($1, $2, $3, $4, $5, now())
		RETURNING id, post_id, author_id, author_name, content, created_at
	`

	var comment Comment
	err = q.QueryRowContext(ctx, query, postID, authorID, authorName, content, companyID).Scan(
		&comment.ID,
		&comment.PostID,
		&comment.AuthorID,
		&comment.AuthorName,
		&comment.Content,
		&comment.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	return &comment, nil
}

// DeleteComment deletes a comment by ID
// Returns sql.ErrNoRows if the comment doesn't exist or doesn't belong to the company
func (r *Repository) DeleteComment(ctx context.Context, commentID string) error {
	q := r.getQueryable(ctx)

	query := `
		DELETE FROM news_comments
		WHERE id = $1
	`

	result, err := q.ExecContext(ctx, query, commentID)
	if err != nil {
		return fmt.Errorf("failed to delete comment: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows // Comment not found or access denied by RLS
	}

	return nil
}

// AddReaction adds a reaction to a post (idempotent via UNIQUE constraint)
// If the user already has this reaction type on this post, it returns the existing reaction
func (r *Repository) AddReaction(ctx context.Context, postID, userID, companyID string, reactionType ReactionType) (*Reaction, error) {
	q := r.getQueryable(ctx)

	// Verify that the post exists and belongs to the company (RLS will handle this)
	var postExists bool
	err := q.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM news_posts WHERE id = $1)", postID).Scan(&postExists)
	if err != nil {
		return nil, fmt.Errorf("failed to check post existence: %w", err)
	}
	if !postExists {
		return nil, sql.ErrNoRows // Post not found or access denied by RLS
	}

	// Insert or return existing reaction (idempotent via ON CONFLICT)
	query := `
		INSERT INTO news_reactions (post_id, user_id, company_id, type, created_at)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (post_id, user_id, type) DO UPDATE
		SET created_at = news_reactions.created_at
		RETURNING id, post_id, user_id, type, created_at
	`

	var reaction Reaction
	err = q.QueryRowContext(ctx, query, postID, userID, companyID, string(reactionType)).Scan(
		&reaction.ID,
		&reaction.PostID,
		&reaction.UserID,
		&reaction.Type,
		&reaction.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to add reaction: %w", err)
	}

	return &reaction, nil
}

// DeleteReaction deletes a reaction by post ID, user ID, and type
// This allows deleting without knowing the reaction ID
// Returns sql.ErrNoRows if the reaction doesn't exist
func (r *Repository) DeleteReaction(ctx context.Context, postID, userID string, reactionType ReactionType) error {
	q := r.getQueryable(ctx)

	query := `
		DELETE FROM news_reactions
		WHERE post_id = $1 AND user_id = $2 AND type = $3
	`

	result, err := q.ExecContext(ctx, query, postID, userID, string(reactionType))
	if err != nil {
		return fmt.Errorf("failed to delete reaction: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows // Reaction not found
	}

	return nil
}

// DeleteReactionByID deletes a reaction by its ID
// Returns sql.ErrNoRows if the reaction doesn't exist or doesn't belong to the company
func (r *Repository) DeleteReactionByID(ctx context.Context, reactionID string) error {
	q := r.getQueryable(ctx)

	query := `
		DELETE FROM news_reactions
		WHERE id = $1
	`

	result, err := q.ExecContext(ctx, query, reactionID)
	if err != nil {
		return fmt.Errorf("failed to delete reaction: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows // Reaction not found or access denied by RLS
	}

	return nil
}

// CreatePost creates a new news post
// RLS will automatically set company_id from session
func (r *Repository) CreatePost(ctx context.Context, req CreatePostRequest, authorID, authorName, companyID string) (*Post, error) {
	q := r.getQueryable(ctx)

	// Generate UUID for new post
	postID := uuid.New().String()

	// Determine which content to use and render HTML if markdown provided
	var contentMarkdown, contentHTML *string
	content := req.Content

	if req.ContentMarkdown != nil && *req.ContentMarkdown != "" {
		// Use markdown as source
		contentMarkdown = req.ContentMarkdown
		html := RenderMarkdownToHTML(*req.ContentMarkdown)
		contentHTML = &html
		content = html // For backward compatibility with content field
	}

	// Insert post
	query := `
		INSERT INTO news_posts (
			id, title, summary, content, content_markdown, content_html,
			category, author_id, author_name,
			priority, is_pinned, company_id, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, now(), now())
		RETURNING id, title, summary, content, content_markdown, content_html,
		          category, author_id, author_name,
		          created_at, updated_at, priority, is_pinned
	`

	var post Post
	err := q.QueryRowContext(
		ctx, query,
		postID, req.Title, req.Summary, content, contentMarkdown, contentHTML,
		req.Category, authorID, authorName, req.Priority, req.IsPinned, companyID,
	).Scan(
		&post.ID, &post.Title, &post.Summary, &post.Content,
		&post.ContentMarkdown, &post.ContentHTML,
		&post.Category, &post.AuthorID, &post.AuthorName,
		&post.CreatedAt, &post.UpdatedAt, &post.Priority, &post.IsPinned,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert post: %w", err)
	}

	// Insert segment associations
	if len(req.SegmentIDs) > 0 {
		segmentQuery := `
			INSERT INTO news_post_segments (post_id, segment_id, company_id)
			VALUES ($1, $2, $3)
		`
		for _, segmentID := range req.SegmentIDs {
			_, err = q.ExecContext(ctx, segmentQuery, postID, segmentID, companyID)
			if err != nil {
				return nil, fmt.Errorf("failed to insert segment association: %w", err)
			}
		}
	}

	post.SegmentIDs = req.SegmentIDs
	return &post, nil
}

// CreatePostRequest represents the data needed to create a post
type CreatePostRequest struct {
	Title           string       `json:"title"`
	Summary         string       `json:"summary"`
	Content         string       `json:"content"`
	ContentMarkdown *string      `json:"contentMarkdown,omitempty"`
	Category        string       `json:"category"`
	Priority        PostPriority `json:"priority"`
	SegmentIDs      []string     `json:"segmentIds"`
	IsPinned        bool         `json:"isPinned"`
}

// UpdatePost updates an existing post
// Returns sql.ErrNoRows if post doesn't exist or doesn't belong to company
func (r *Repository) UpdatePost(ctx context.Context, postID string, req UpdatePostRequest, companyID string) (*Post, error) {
	q := r.getQueryable(ctx)

	// Verify post exists and belongs to company
	var exists bool
	err := q.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM news_posts WHERE id = $1)", postID).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("failed to check post existence: %w", err)
	}
	if !exists {
		return nil, sql.ErrNoRows
	}

	// Build dynamic update query based on provided fields
	updates := []string{}
	args := []interface{}{}
	argPos := 1

	if req.Title != nil {
		updates = append(updates, fmt.Sprintf("title = $%d", argPos))
		args = append(args, *req.Title)
		argPos++
	}
	if req.Summary != nil {
		updates = append(updates, fmt.Sprintf("summary = $%d", argPos))
		args = append(args, *req.Summary)
		argPos++
	}

	// Handle markdown content update
	if req.ContentMarkdown != nil {
		// Client sent markdown - render to HTML
		html := RenderMarkdownToHTML(*req.ContentMarkdown)

		updates = append(updates, fmt.Sprintf("content_markdown = $%d", argPos))
		args = append(args, *req.ContentMarkdown)
		argPos++

		updates = append(updates, fmt.Sprintf("content_html = $%d", argPos))
		args = append(args, html)
		argPos++

		// Update legacy content field with HTML
		updates = append(updates, fmt.Sprintf("content = $%d", argPos))
		args = append(args, html)
		argPos++
	} else if req.Content != nil {
		// Fallback for legacy content field only
		updates = append(updates, fmt.Sprintf("content = $%d", argPos))
		args = append(args, *req.Content)
		argPos++
	}

	if req.Category != nil {
		updates = append(updates, fmt.Sprintf("category = $%d", argPos))
		args = append(args, *req.Category)
		argPos++
	}
	if req.Priority != nil {
		updates = append(updates, fmt.Sprintf("priority = $%d", argPos))
		args = append(args, *req.Priority)
		argPos++
	}
	if req.IsPinned != nil {
		updates = append(updates, fmt.Sprintf("is_pinned = $%d", argPos))
		args = append(args, *req.IsPinned)
		argPos++
	}

	// Always update updated_at
	updates = append(updates, "updated_at = now()")

	// Add postID as last argument
	args = append(args, postID)

	query := fmt.Sprintf(`
		UPDATE news_posts
		SET %s
		WHERE id = $%d
		RETURNING id, title, summary, content, content_markdown, content_html,
		          category, author_id, author_name,
		          created_at, updated_at, priority, is_pinned
	`, strings.Join(updates, ", "), argPos)

	var post Post
	err = q.QueryRowContext(ctx, query, args...).Scan(
		&post.ID, &post.Title, &post.Summary, &post.Content,
		&post.ContentMarkdown, &post.ContentHTML,
		&post.Category, &post.AuthorID, &post.AuthorName,
		&post.CreatedAt, &post.UpdatedAt, &post.Priority, &post.IsPinned,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update post: %w", err)
	}

	// Update segment associations if provided
	if req.SegmentIDs != nil {
		// Delete existing associations
		_, err = q.ExecContext(ctx, "DELETE FROM news_post_segments WHERE post_id = $1", postID)
		if err != nil {
			return nil, fmt.Errorf("failed to delete old segment associations: %w", err)
		}

		// Insert new associations
		if len(req.SegmentIDs) > 0 {
			segmentQuery := `
				INSERT INTO news_post_segments (post_id, segment_id, company_id)
				VALUES ($1, $2, $3)
			`
			for _, segmentID := range req.SegmentIDs {
				_, err = q.ExecContext(ctx, segmentQuery, postID, segmentID, companyID)
				if err != nil {
					return nil, fmt.Errorf("failed to insert segment association: %w", err)
				}
			}
		}
	}

	// Fetch segment IDs
	segmentIDs, err := r.getSegmentIDsForPost(ctx, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch segment IDs: %w", err)
	}
	post.SegmentIDs = segmentIDs

	return &post, nil
}

// UpdatePostRequest represents the fields that can be updated (all optional)
type UpdatePostRequest struct {
	Title           *string       `json:"title,omitempty"`
	Summary         *string       `json:"summary,omitempty"`
	Content         *string       `json:"content,omitempty"`
	ContentMarkdown *string       `json:"contentMarkdown,omitempty"`
	Category        *string       `json:"category,omitempty"`
	Priority        *PostPriority `json:"priority,omitempty"`
	SegmentIDs      []string      `json:"segmentIds,omitempty"`
	IsPinned        *bool         `json:"isPinned,omitempty"`
}

// DeletePost deletes a post and all associated data (comments, reactions, read receipts, segments)
// Returns sql.ErrNoRows if post doesn't exist or doesn't belong to company
func (r *Repository) DeletePost(ctx context.Context, postID string) error {
	q := r.getQueryable(ctx)

	// Note: Foreign key constraints with CASCADE will handle deletion of:
	// - news_comments
	// - news_reactions
	// - news_read_receipts
	// - news_post_segments

	result, err := q.ExecContext(ctx, "DELETE FROM news_posts WHERE id = $1", postID)
	if err != nil {
		return fmt.Errorf("failed to delete post: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows // Post not found or access denied by RLS
	}

	return nil
}
