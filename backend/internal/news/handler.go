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

// GetComments handles GET /api/news/posts/{id}/comments
// Returns all comments for a post, sorted by creation time
func (h *Handler) GetComments(w http.ResponseWriter, r *http.Request) {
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

	// Verify that the post exists and user has access (via RLS)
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

	// Fetch comments from repository
	comments, err := h.repo.GetComments(r.Context(), postID)
	if err != nil {
		log.Printf("Error fetching comments for post %s: %v", postID, err)
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch comments")
		return
	}

	// Build response
	response := GetCommentsResponse{
		Items: comments,
	}

	// Handle empty results
	if response.Items == nil {
		response.Items = []Comment{}
	}

	// Write JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

// CreateComment handles POST /api/news/posts/{id}/comments
// Creates a new comment on a post
func (h *Handler) CreateComment(w http.ResponseWriter, r *http.Request) {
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

	// Parse request body
	var req CreateCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body")
		return
	}

	// Validate content
	if req.Content == "" {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Comment content is required")
		return
	}
	if len(req.Content) > 2000 {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Comment content exceeds maximum length of 2000 characters")
		return
	}

	// TODO: Get author name from user database or JWT token
	authorName := "Mock User" // Placeholder

	// Create comment in repository
	comment, err := h.repo.CreateComment(r.Context(), postID, userID, authorName, req.Content, companyID)
	if err != nil {
		if err == sql.ErrNoRows {
			h.writeError(w, http.StatusNotFound, "NOT_FOUND", "Post not found")
			return
		}
		log.Printf("Error creating comment for post %s: %v", postID, err)
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create comment")
		return
	}

	// Build response
	response := CreateCommentResponse{
		Comment: *comment,
	}

	// Write JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

// DeleteComment handles DELETE /api/news/comments/{commentId}
// Deletes a comment (only by owner or admin)
func (h *Handler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	// Only accept DELETE requests
	if r.Method != http.MethodDelete {
		h.writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed")
		return
	}

	// Extract comment ID from URL parameter
	commentID := chi.URLParam(r, "commentId")
	if commentID == "" {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Comment ID is required")
		return
	}

	// Validate UUID format
	if !ValidateUUID(commentID) {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid comment ID format")
		return
	}

	// TODO: Verify that user is the comment owner or admin
	// For now, RLS will handle access control via company_id

	// Delete comment from repository
	err := h.repo.DeleteComment(r.Context(), commentID)
	if err != nil {
		if err == sql.ErrNoRows {
			h.writeError(w, http.StatusNotFound, "NOT_FOUND", "Comment not found")
			return
		}
		log.Printf("Error deleting comment %s: %v", commentID, err)
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete comment")
		return
	}

	// Build response
	response := DeleteCommentResponse{
		Success: true,
	}

	// Write JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

// AddReaction handles POST /api/news/posts/{id}/reactions
// Adds a reaction to a post (idempotent)
func (h *Handler) AddReaction(w http.ResponseWriter, r *http.Request) {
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
	userID := extractUserIDFromContext(r)
	if userID == "" {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing user context")
		return
	}

	// Parse request body
	var req AddReactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body")
		return
	}

	// Validate reaction type
	if !isValidReactionType(req.Type) {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid reaction type")
		return
	}

	// Add reaction in repository
	reaction, err := h.repo.AddReaction(r.Context(), postID, userID, companyID, req.Type)
	if err != nil {
		if err == sql.ErrNoRows {
			h.writeError(w, http.StatusNotFound, "NOT_FOUND", "Post not found")
			return
		}
		log.Printf("Error adding reaction to post %s: %v", postID, err)
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to add reaction")
		return
	}

	// Build response
	response := AddReactionResponse{
		Reaction: *reaction,
	}

	// Write JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

// DeleteReaction handles DELETE /api/news/posts/{id}/reactions/{type}
// Deletes a reaction by post ID and type
func (h *Handler) DeleteReaction(w http.ResponseWriter, r *http.Request) {
	// Only accept DELETE requests
	if r.Method != http.MethodDelete {
		h.writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed")
		return
	}

	// Extract post ID from URL parameter
	postID := chi.URLParam(r, "id")
	if postID == "" {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Post ID is required")
		return
	}

	// Extract reaction type from URL parameter
	reactionTypeStr := chi.URLParam(r, "type")
	if reactionTypeStr == "" {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Reaction type is required")
		return
	}

	reactionType := ReactionType(reactionTypeStr)
	if !isValidReactionType(reactionType) {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid reaction type")
		return
	}

	// Validate UUID format for post ID
	if !ValidateUUID(postID) {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid post ID format")
		return
	}

	// Get user_id from context
	userID := extractUserIDFromContext(r)
	if userID == "" {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing user context")
		return
	}

	// Delete reaction from repository
	err := h.repo.DeleteReaction(r.Context(), postID, userID, reactionType)
	if err != nil {
		if err == sql.ErrNoRows {
			h.writeError(w, http.StatusNotFound, "NOT_FOUND", "Reaction not found")
			return
		}
		log.Printf("Error deleting reaction for post %s: %v", postID, err)
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete reaction")
		return
	}

	// Build response
	response := DeleteReactionResponse{
		Success: true,
	}

	// Write JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

// DeleteReactionByID handles DELETE /api/news/reactions/{reactionId}
// Deletes a reaction by its ID (alternative endpoint)
func (h *Handler) DeleteReactionByID(w http.ResponseWriter, r *http.Request) {
	// Only accept DELETE requests
	if r.Method != http.MethodDelete {
		h.writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed")
		return
	}

	// Extract reaction ID from URL parameter
	reactionID := chi.URLParam(r, "reactionId")
	if reactionID == "" {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Reaction ID is required")
		return
	}

	// Validate UUID format
	if !ValidateUUID(reactionID) {
		h.writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid reaction ID format")
		return
	}

	// Delete reaction from repository
	err := h.repo.DeleteReactionByID(r.Context(), reactionID)
	if err != nil {
		if err == sql.ErrNoRows {
			h.writeError(w, http.StatusNotFound, "NOT_FOUND", "Reaction not found")
			return
		}
		log.Printf("Error deleting reaction %s: %v", reactionID, err)
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete reaction")
		return
	}

	// Build response
	response := DeleteReactionResponse{
		Success: true,
	}

	// Write JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

// isValidReactionType checks if a reaction type is valid
func isValidReactionType(reactionType ReactionType) bool {
	return reactionType == ReactionLike ||
		reactionType == ReactionLove ||
		reactionType == ReactionSeen
}

// CreatePost handles POST /api/news/posts
// Creates a new news post (admin/author only)
func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	// Extract company ID from header (later from JWT)
	companyID := r.Header.Get("X-Company-ID")
	if companyID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_COMPANY_ID", "Company ID header is required", nil)
		return
	}

	// TODO: Extract user ID and name from JWT token
	// For now, use mock values from header
	userID := r.Header.Get("X-User-ID")
	userName := r.Header.Get("X-User-Name")
	if userID == "" {
		userID = "user-admin" // Mock admin user
		userName = "Admin Bruker"
	}

	// Parse request body
	var req CreatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body", nil)
		return
	}

	// Validate required fields
	if req.Title == "" {
		respondWithError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Title is required", nil)
		return
	}
	if req.Summary == "" {
		respondWithError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Summary is required", nil)
		return
	}
	if req.Content == "" {
		respondWithError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Content is required", nil)
		return
	}
	if req.Category == "" {
		respondWithError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Category is required", nil)
		return
	}
	if len(req.SegmentIDs) == 0 {
		respondWithError(w, http.StatusBadRequest, "VALIDATION_ERROR", "At least one segment is required", nil)
		return
	}

	// Create post
	post, err := h.repo.CreatePost(r.Context(), req, userID, userName, companyID)
	if err != nil {
		log.Printf("Error creating post: %v", err)
		respondWithError(w, http.StatusInternalServerError, "CREATE_ERROR", "Failed to create post", nil)
		return
	}

	// Build response
	response := struct {
		Post *Post `json:"post"`
	}{
		Post: post,
	}

	// Write JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

// UpdatePost handles PATCH /api/news/posts/:id
// Updates an existing post (admin/author only)
func (h *Handler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	// Extract post ID from URL
	postID := chi.URLParam(r, "id")
	if postID == "" || !ValidateUUID(postID) {
		respondWithError(w, http.StatusBadRequest, "INVALID_POST_ID", "Invalid post ID", nil)
		return
	}

	// Extract company ID from header
	companyID := r.Header.Get("X-Company-ID")
	if companyID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_COMPANY_ID", "Company ID header is required", nil)
		return
	}

	// Parse request body
	var req UpdatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body", nil)
		return
	}

	// Validate provided fields
	if req.Title != nil && *req.Title == "" {
		respondWithError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Title cannot be empty", nil)
		return
	}
	if req.Summary != nil && *req.Summary == "" {
		respondWithError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Summary cannot be empty", nil)
		return
	}
	if req.Content != nil && *req.Content == "" {
		respondWithError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Content cannot be empty", nil)
		return
	}

	// Update post
	post, err := h.repo.UpdatePost(r.Context(), postID, req, companyID)
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, http.StatusNotFound, "POST_NOT_FOUND", "Post not found", nil)
			return
		}
		log.Printf("Error updating post: %v", err)
		respondWithError(w, http.StatusInternalServerError, "UPDATE_ERROR", "Failed to update post", nil)
		return
	}

	// Build response
	response := struct {
		Post *Post `json:"post"`
	}{
		Post: post,
	}

	// Write JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

// DeletePost handles DELETE /api/news/posts/:id
// Deletes a post (admin only)
func (h *Handler) DeletePost(w http.ResponseWriter, r *http.Request) {
	// Extract post ID from URL
	postID := chi.URLParam(r, "id")
	if postID == "" || !ValidateUUID(postID) {
		respondWithError(w, http.StatusBadRequest, "INVALID_POST_ID", "Invalid post ID", nil)
		return
	}

	// Extract company ID from header (for RLS context)
	companyID := r.Header.Get("X-Company-ID")
	if companyID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_COMPANY_ID", "Company ID header is required", nil)
		return
	}

	// Delete post
	err := h.repo.DeletePost(r.Context(), postID)
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, http.StatusNotFound, "POST_NOT_FOUND", "Post not found", nil)
			return
		}
		log.Printf("Error deleting post: %v", err)
		respondWithError(w, http.StatusInternalServerError, "DELETE_ERROR", "Failed to delete post", nil)
		return
	}

	// Build response
	response := struct {
		Success bool `json:"success"`
	}{
		Success: true,
	}

	// Write JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}
