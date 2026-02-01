package post

import (
	handlers "real-time-forum/internal/http"
	"encoding/json"
	"net/http"

	"real-time-forum/internal/db"
)

// GetPostsHandler handles GET /api/posts: returns posts list JSON.
func GetPostsHandler(w http.ResponseWriter, r *http.Request) {
	limit := 10
	offset := parsePostOffset(r)
	categoryID := r.URL.Query().Get("category_id")
	userID := handlers.GetOptionalUserID(r)

	query, args := buildPostsQuery(categoryID, userID, limit, offset)
	rows, err := db.DB.Query(query, args...)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	posts := scanPosts(rows)
	json.NewEncoder(w).Encode(posts)
}
