package post

import (
	handlers "real-time-forum/internal/http"
	"encoding/json"
	"net/http"
	"time"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/models"

	"github.com/gofrs/uuid"
)

// CreatePostHandler handles POST /api/posts: validates input, saves post, broadcasts, returns JSON message.
func CreatePostHandler(h *handlers.WSHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		user, ok := r.Context().Value(auth.UserKey).(*models.User)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		var req CreatePostRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}
		if req.Title == "" || req.Content == "" || len(req.CategoryIDs) == 0 {
			http.Error(w, "Missing fields", http.StatusBadRequest)
			return
		}
		post, err := buildNewPost(user, req)
		if err != nil {
			http.Error(w, "Failed to create post", http.StatusInternalServerError)
			return
		}
		if err := createPostAndCategories(post, req.CategoryIDs); err != nil {
			if err == ErrInvalidCategory {
				http.Error(w, "Invalid category", http.StatusBadRequest)
				return
			}
			http.Error(w, "Failed to create post", http.StatusInternalServerError)
			return
		}
		broadcastNewPost(h, post)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"message": "Post created"})
	}
}

// buildNewPost builds a Post model from request + user with timestamps.
func buildNewPost(user *models.User, req CreatePostRequest) (models.Post, error) {
	postID, err := uuid.NewV4()
	if err != nil {
		return models.Post{}, err
	}
	return models.Post{
		ID:           postID.String(),
		UserID:       user.ID,
		Title:        req.Title,
		Content:      req.Content,
		CreatedAt:    time.Now(),
		Author:       user.Nickname,
		Likes:        0,
		Dislikes:     0,
		UserReaction: 0,
	}, nil
}
