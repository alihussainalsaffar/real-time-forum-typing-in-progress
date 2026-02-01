package auth

/**
 * FILE: me.go
 * PURPOSE: Returns the authenticated user's details.
 */

import (
	"encoding/json"
	"net/http"
	"real-time-forum/internal/auth"
	"real-time-forum/internal/models"
)

/**
 * METHOD: MeHandler
 * PURPOSE: Returns details of the currently logged-in user.
 * NOTE: This is wrapped by AuthMiddleware, so it only runs if the cookie is valid.
 */
func MeHandler(w http.ResponseWriter, r *http.Request) {
	// Get user from context (placed there by AuthMiddleware)
	user := r.Context().Value(auth.UserKey).(*models.User)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}
