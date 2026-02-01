package auth

/**
 * FILE: middleware.go
 * PURPOSE: Contains code that runs BEFORE the main handler logic.
 *          It's used here to verify if a user is logged in before allowing access
 *          to certain "protected" routes (like creating a post).
 */

import (
	"context"
	"net/http"
)

// contextKey is a custom type for context keys to avoid collisions with other packages.
type contextKey string

// UserKey is the unique key we use to store the user object in the request context.
const UserKey contextKey = "user"

// AuthMiddleware checks session cookie, loads user, and injects it into request context.
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Try to get the "session_token" cookie from the browser's request.
		cookie, err := r.Cookie("session_token")
		if err != nil {
			if err == http.ErrNoCookie {
				// No cookie found means the user is not logged in.
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		// 2. Look up the user in the database using the session token.
		user, err := GetUserBySessionToken(cookie.Value)
		if err != nil {
			// Token might be invalid or expired.
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// 3. Success! Store the user object in the "request context".
		// This makes the user info available to the actual handler (next).
		ctx := context.WithValue(r.Context(), UserKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
