package news

import "time"

// Domain types based on API_DESIGN.md

// PostPriority represents the priority level of a post
type PostPriority string

const (
	PriorityNormal    PostPriority = "normal"
	PriorityImportant PostPriority = "important"
	PriorityCritical  PostPriority = "critical"
)

// Post represents a news post
type Post struct {
	ID         string       `json:"id" db:"id"`
	Title      string       `json:"title" db:"title"`
	Summary    string       `json:"summary" db:"summary"`
	Content    string       `json:"content" db:"content"`
	Category   string       `json:"category" db:"category"`
	AuthorID   string       `json:"authorId" db:"author_id"`
	AuthorName *string      `json:"authorName,omitempty" db:"author_name"`
	CreatedAt  time.Time    `json:"createdAt" db:"created_at"`
	UpdatedAt  time.Time    `json:"updatedAt" db:"updated_at"`
	Priority   PostPriority `json:"priority" db:"priority"`
	SegmentIDs []string     `json:"segmentIds" db:"-"`
	IsPinned   bool         `json:"isPinned" db:"is_pinned"`
}

// PostListItem extends Post with metadata for list views
type PostListItem struct {
	Post
	TotalReactions int  `json:"totalReactions"`
	TotalComments  int  `json:"totalComments"`
	TotalReads     int  `json:"totalReads"`
	HasUserRead    *bool `json:"hasUserRead,omitempty"`
}

// GetPostsResponse is the response for GET /api/news/posts
type GetPostsResponse struct {
	Items      []PostListItem `json:"items"`
	Page       int            `json:"page"`
	PageSize   int            `json:"pageSize"`
	TotalItems int            `json:"totalItems"`
	TotalPages int            `json:"totalPages"`
}

// PostFilters represents query parameters for filtering posts
type PostFilters struct {
	Category  string
	Priority  string
	Search    string
	Page      int
	PageSize  int
	SegmentID string
}

// PostStats represents aggregated statistics for a single post
type PostStats struct {
	TotalReactions int `json:"totalReactions"`
	TotalComments  int `json:"totalComments"`
	TotalReads     int `json:"totalReads"`
	UniqueReaders  int `json:"uniqueReaders"`
}

// GetPostResponse is the response for GET /api/news/posts/{id}
type GetPostResponse struct {
	Post  Post      `json:"post"`
	Stats PostStats `json:"stats"`
}

// ApiError represents a consistent error response
type ApiError struct {
	Error   string      `json:"error"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// ReadReceipt represents a simple read tracking record (V1)
// Tracks that "user X has read post Y" per company
type ReadReceipt struct {
	ID        string    `json:"id" db:"id"`
	PostID    string    `json:"postId" db:"post_id"`
	UserID    string    `json:"userId" db:"user_id"`
	CompanyID string    `json:"companyId" db:"company_id"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
}
