package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"

	"kommunikasjon/internal/database"
	appMiddleware "kommunikasjon/internal/middleware"
	"kommunikasjon/internal/news"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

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
	r.Use(corsMiddleware)           // Enable CORS for frontend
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
		r.Get("/posts/{id}", newsHandler.GetPostByID)   // GET single post
		r.Post("/posts", newsHandler.CreatePost)        // Create post (admin)
		r.Patch("/posts/{id}", newsHandler.UpdatePost)  // Update post (admin)
		r.Delete("/posts/{id}", newsHandler.DeletePost) // Delete post (admin)

		// Comments endpoints
		r.Get("/posts/{id}/comments", newsHandler.GetComments)  // List comments
		r.Post("/posts/{id}/comments", newsHandler.CreateComment) // Create comment
		r.Delete("/comments/{commentId}", newsHandler.DeleteComment) // Delete comment

		// Reactions endpoints
		r.Post("/posts/{id}/reactions", newsHandler.AddReaction)              // Add reaction
		r.Delete("/posts/{id}/reactions/{type}", newsHandler.DeleteReaction)  // Remove reaction by type
		r.Delete("/reactions/{reactionId}", newsHandler.DeleteReactionByID)   // Remove reaction by ID

		// Read receipts
		r.Post("/posts/{id}/read", newsHandler.MarkPostAsRead)  // Mark as read

		// Stats endpoints
		r.Get("/posts/{id}/stats", notImplemented)     // Post stats
		r.Get("/stats/overview", notImplemented)       // Overview stats

		// Segments endpoints
		r.Get("/segments", notImplemented)             // List segments
	})
}

// corsMiddleware adds CORS headers to allow frontend access
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Allow any localhost origin in development
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Company-ID, X-User-ID")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Max-Age", "86400") // 24 hours

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// notImplemented is a placeholder handler for endpoints not yet implemented
func notImplemented(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	w.Write([]byte(`{"error":"NOT_IMPLEMENTED","message":"This endpoint is not yet implemented"}`))
}
