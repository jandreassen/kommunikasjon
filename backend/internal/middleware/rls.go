package middleware

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
)

// contextKey is a custom type for context keys to avoid collisions
type contextKey string

const companyIDKey contextKey = "companyID"

// RLSMiddleware sets the PostgreSQL RLS context per request
// It extracts company_id from JWT token and sets it in database session
func RLSMiddleware(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// TODO: Extract company_id from JWT token
			// For now, we'll use a placeholder until JWT auth is integrated
			// In production, this should:
			// 1. Parse Authorization header
			// 2. Validate JWT token
			// 3. Extract company_id from token claims

			companyID := extractCompanyIDFromToken(r)

			if companyID == "" {
				// No company ID found - return 401
				http.Error(w, "Unauthorized: Missing company context", http.StatusUnauthorized)
				return
			}

			// Set RLS context in database session
			// This must be done per request/transaction
			ctx := r.Context()

			// Begin a transaction for this request
			// In production, you might use a connection pool with session-level settings
			tx, err := db.BeginTx(ctx, nil)
			if err != nil {
				log.Printf("Failed to begin transaction: %v", err)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			defer tx.Rollback() // Rollback if not committed

			// Set the RLS context variable for this transaction
			query := fmt.Sprintf("SET LOCAL app.current_company_id = '%s'", companyID)
			_, err = tx.ExecContext(ctx, query)
			if err != nil {
				log.Printf("Failed to set RLS context: %v", err)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
		log.Printf("RLS: Set company_id to '%s' for %s %s", companyID, r.Method, r.URL.Path)

			// Add company_id to request context for handlers to use
			ctx = context.WithValue(ctx, companyIDKey, companyID)

			// Store transaction in context so handlers can use it
			ctx = context.WithValue(ctx, "tx", tx)

			// Call next handler with updated context
			next.ServeHTTP(w, r.WithContext(ctx))

			// Commit transaction if we get here without errors
			if err := tx.Commit(); err != nil {
				log.Printf("Failed to commit transaction: %v", err)
			}
		})
	}
}

// extractCompanyIDFromToken extracts company_id from JWT token
// TODO: Implement actual JWT parsing when auth is integrated
func extractCompanyIDFromToken(r *http.Request) string {
	// Placeholder implementation
	// In production, this should:
	// 1. Get Authorization header: r.Header.Get("Authorization")
	// 2. Parse JWT token
	// 3. Validate signature
	// 4. Extract company_id from claims

	// For development/testing, allow setting company_id via header
	if devCompanyID := r.Header.Get("X-Company-ID"); devCompanyID != "" {
		return devCompanyID
	}

	// Return empty string if no company ID found
	// This will trigger 401 Unauthorized
	return ""
}

// GetCompanyID retrieves company_id from request context
func GetCompanyID(ctx context.Context) string {
	if companyID, ok := ctx.Value(companyIDKey).(string); ok {
		return companyID
	}
	return ""
}

// GetTx retrieves the transaction from request context
func GetTx(ctx context.Context) (*sql.Tx, bool) {
	if tx, ok := ctx.Value("tx").(*sql.Tx); ok {
		return tx, true
	}
	return nil, false
}
