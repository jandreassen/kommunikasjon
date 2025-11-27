package news

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// Repository handles database operations for news module
type Repository struct {
	db *sql.DB
}

// NewRepository creates a new news repository
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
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

	var totalCount int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalCount)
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
			SELECT post_id, COALESCE(SUM(read_count), 0) as total_reads
			FROM news_read_receipts
			GROUP BY post_id
		) read_counts ON read_counts.post_id = p.id
		WHERE %s
		ORDER BY p.is_pinned DESC, p.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argPos, argPos+1)

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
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

		// Fetch segment IDs for this post
		segmentIDs, err := r.getSegmentIDsForPost(ctx, item.ID)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to fetch segment IDs for post %s: %w", item.ID, err)
		}
		item.SegmentIDs = segmentIDs

		posts = append(posts, item)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating posts: %w", err)
	}

	return posts, totalCount, nil
}

// getSegmentIDsForPost retrieves segment IDs associated with a post
func (r *Repository) getSegmentIDsForPost(ctx context.Context, postID string) ([]string, error) {
	query := `
		SELECT segment_id
		FROM news_post_segments
		WHERE post_id = $1
	`

	rows, err := r.db.QueryContext(ctx, query, postID)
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
	// Query for post with aggregated stats
	// RLS will automatically filter by company_id set in the session
	query := `
		SELECT
			p.id,
			p.title,
			p.summary,
			p.content,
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
				COALESCE(SUM(read_count), 0) as total_reads,
				COUNT(DISTINCT user_id) as unique_readers
			FROM news_read_receipts
			GROUP BY post_id
		) read_counts ON read_counts.post_id = p.id
		WHERE p.id = $1
	`

	var post Post
	var stats PostStats

	err := r.db.QueryRowContext(ctx, query, postID).Scan(
		&post.ID,
		&post.Title,
		&post.Summary,
		&post.Content,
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
	query := `
		INSERT INTO news_read_receipts (post_id, user_id, company_id, created_at)
		VALUES ($1, $2, $3, now())
		ON CONFLICT (company_id, post_id, user_id) DO NOTHING
	`

	_, err := r.db.ExecContext(ctx, query, postID, userID, companyID)
	if err != nil {
		return fmt.Errorf("failed to mark post as read: %w", err)
	}

	return nil
}
