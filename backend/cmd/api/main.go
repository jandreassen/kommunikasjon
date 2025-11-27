package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"kommunikasjon/internal/database"
	appMiddleware "kommunikasjon/internal/middleware"
	"kommunikasjon/internal/news"
)

func main() {
	// Load database configuration
	dbConfig := database.NewConfig()

	// Connect to database
	db, err := database.Connect(dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize news module
	newsRepo := news.NewRepository(db)
	newsHandler := news.NewHandler(newsRepo)

	// Setup Chi router
	r := chi.NewRouter()

	// Apply global middleware
	r.Use(middleware.Logger)        // Log all requests
	r.Use(middleware.Recoverer)     // Recover from panics
	r.Use(appMiddleware.RLSMiddleware(db)) // Set RLS context per request

	// Register routes
	setupRoutes(r, newsHandler)

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Start server
	log.Printf("Starting server on port %s", port)
	log.Printf("News API available at: http://localhost:%s/api/news", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// setupRoutes configures all API routes
func setupRoutes(r *chi.Mux, newsHandler *news.Handler) {
	// API route group
	r.Route("/api/news", func(r chi.Router) {
		// Posts endpoints
		r.Get("/posts", newsHandler.GetPosts)
		r.Get("/posts/{id}", newsHandler.GetPostByID)  // GET single post

		// TODO: Implement these endpoints
		r.Post("/posts", notImplemented)               // Create post
		r.Patch("/posts/{id}", notImplemented)         // Update post
		r.Delete("/posts/{id}", notImplemented)        // Delete post

		// Comments endpoints
		r.Get("/posts/{id}/comments", notImplemented)  // List comments
		r.Post("/posts/{id}/comments", notImplemented) // Create comment
		r.Delete("/comments/{commentId}", notImplemented) // Delete comment

		// Reactions endpoints
		r.Post("/posts/{id}/reactions", notImplemented)   // Add reaction
		r.Delete("/reactions/{reactionId}", notImplemented) // Remove reaction

		// Read receipts
		r.Post("/posts/{id}/read", newsHandler.MarkPostAsRead)  // Mark as read

		// Stats endpoints
		r.Get("/posts/{id}/stats", notImplemented)     // Post stats
		r.Get("/stats/overview", notImplemented)       // Overview stats

		// Segments endpoints
		r.Get("/segments", notImplemented)             // List segments
	})
}

// notImplemented is a placeholder handler for endpoints not yet implemented
func notImplemented(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	w.Write([]byte(`{"error":"NOT_IMPLEMENTED","message":"This endpoint is not yet implemented"}`))
}
