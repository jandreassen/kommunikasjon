package news

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	appMiddleware "kommunikasjon/internal/middleware"
)

// Handler handles HTTP requests for the news module
type Handler struct {
	repo *Repository
}

// NewHandler creates a new news handler
func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

// GetPosts handles GET /api/news/posts
// Returns paginated list of posts with aggregated metadata
func (h *Handler) GetPosts(w http.ResponseWriter, r *http.Request) {
	// Only accept GET requests
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed")
		return
	}

	// Parse query parameters
	filters := PostFilters{
		Category:  r.URL.Query().Get("category"),
		Priority:  r.URL.Query().Get("priority"),
		Search:    r.URL.Query().Get("search"),
		SegmentID: r.URL.Query().Get("segmentId"),
		Page:      parseIntParam(r.URL.Query().Get("page"), 1),
		PageSize:  parseIntParam(r.URL.Query().Get("pageSize"), 20),
	}

	// Validate priority if provided
	if filters.Priority != "" {
		if !isValidPriority(filters.Priority) {
			h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid priority value")
			return
		}
	}

	// Fetch posts from repository
	posts, totalCount, err := h.repo.GetPosts(r.Context(), filters)
	if err != nil {
		log.Printf("Error fetching posts: %v", err)
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch posts")
		return
	}

	// Calculate pagination metadata
	totalPages := (totalCount + filters.PageSize - 1) / filters.PageSize
	if totalPages == 0 {
		totalPages = 1
	}

	// Build response
	response := GetPostsResponse{
		Items:      posts,
		Page:       filters.Page,
		PageSize:   filters.PageSize,
		TotalItems: totalCount,
		TotalPages: totalPages,
	}

	// Handle empty results
	if response.Items == nil {
		response.Items = []PostListItem{}
	}

	// Write JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

// writeError writes a standardized error response
func (h *Handler) writeError(w http.ResponseWriter, statusCode int, errorCode, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ApiError{
		Error:   errorCode,
		Message: message,
	})
}

// parseIntParam parses an integer query parameter with a default value
func parseIntParam(param string, defaultValue int) int {
	if param == "" {
		return defaultValue
	}
	val, err := strconv.Atoi(param)
	if err != nil || val < 1 {
		return defaultValue
	}
	return val
}

// GetPostByID handles GET /api/news/posts/{id}
// Returns a single post with aggregated statistics
func (h *Handler) GetPostByID(w http.ResponseWriter, r *http.Request) {
	// Only accept GET requests
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed")
		return
	}

	// Extract post ID from URL parameter
	postID := chi.URLParam(r, "id")
	if postID == "" {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Post ID is required")
		return
	}

	// Validate UUID format
	if !ValidateUUID(postID) {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid post ID format")
		return
	}

	// Fetch post from repository
	// RLS middleware has already set company_id context in the database session
	response, err := h.repo.GetPostByID(r.Context(), postID)
	if err != nil {
		if err == sql.ErrNoRows {
			h.writeError(w, http.StatusNotFound, "NOT_FOUND", "Post not found")
			return
		}
		log.Printf("Error fetching post %s: %v", postID, err)
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch post")
		return
	}

	// Write JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

// isValidPriority checks if a priority string is valid
func isValidPriority(priority string) bool {
	return priority == string(PriorityNormal) ||
		priority == string(PriorityImportant) ||
		priority == string(PriorityCritical)
}

// MarkPostAsRead handles POST /api/news/posts/{id}/read
// Tracks that a user has read a post (idempotent)
// Returns 204 No Content on success
func (h *Handler) MarkPostAsRead(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed")
		return
	}

	// Extract post ID from URL parameter
	postID := chi.URLParam(r, "id")
	if postID == "" {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Post ID is required")
		return
	}

	// Validate UUID format
	if !ValidateUUID(postID) {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid post ID format")
		return
	}

	// Get company_id from context (set by RLS middleware)
	companyID := appMiddleware.GetCompanyID(r.Context())
	if companyID == "" {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing company context")
		return
	}

	// Get user_id from context
	// TODO: Extract from JWT token when auth is integrated
	userID := extractUserIDFromContext(r)
	if userID == "" {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing user context")
		return
	}

	// Verify that the post exists and belongs to the company
	// This will return sql.ErrNoRows if post doesn't exist or doesn't belong to company (via RLS)
	_, err := h.repo.GetPostByID(r.Context(), postID)
	if err != nil {
		if err == sql.ErrNoRows {
			h.writeError(w, http.StatusNotFound, "NOT_FOUND", "Post not found")
			return
		}
		log.Printf("Error checking post existence %s: %v", postID, err)
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to verify post")
		return
	}

	// Mark post as read (idempotent)
	err = h.repo.MarkPostAsRead(r.Context(), postID, userID, companyID)
	if err != nil {
		log.Printf("Error marking post as read %s for user %s: %v", postID, userID, err)
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to mark post as read")
		return
	}

	// Return 204 No Content (success, no body)
	w.WriteHeader(http.StatusNoContent)
}

// extractUserIDFromContext extracts user_id from request context
// TODO: Get from JWT token when auth is integrated
func extractUserIDFromContext(r *http.Request) string {
	// Placeholder: Allow X-User-ID header for development/testing
	if devUserID := r.Header.Get("X-User-ID"); devUserID != "" {
		return devUserID
	}
	return ""
}
