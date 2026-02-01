package comment

import (
	handlers "real-time-forum/internal/http"
	"encoding/json"
	"net/http"
	"strings"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/models"
)

// CreateCommentHandler handles POST /api/posts/{id}/comments: saves comment and broadcasts.
func CreateCommentHandler(h *handlers.WSHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		postID := parseCommentPostID(r.URL.Path)
		if postID == "" {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}
		user, ok := r.Context().Value(auth.UserKey).(*models.User)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		var req CreateCommentRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(req.Content) == "" {
			http.Error(w, "Content required", http.StatusBadRequest)
			return
		}
		comment, err := buildComment(user, postID, req.Content)
		if err != nil {
			http.Error(w, "Failed to create comment", http.StatusInternalServerError)
			return
		}
		if err := insertComment(comment); err != nil {
			http.Error(w, "Failed to create comment", http.StatusInternalServerError)
			return
		}
		broadcastNewComment(h, comment)
		w.WriteHeader(http.StatusCreated)
	}
}
