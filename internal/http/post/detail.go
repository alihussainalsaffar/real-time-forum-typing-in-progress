package post

/**
 * FILE: detail.go
 * PURPOSE: Fetches a single post and its categories.
 */

import (
	handlers "real-time-forum/internal/http"
	"database/sql"
	"encoding/json"
	"net/http"
	"real-time-forum/internal/db"
	"real-time-forum/internal/models"
)

/**
 * METHOD: GetPostHandler
 * PURPOSE: Retrieves full details of a single post, including its categories.
 * INPUT: Post ID in the URL path.
 * OUTPUT: JSON Post object.
 */
func GetPostHandler(w http.ResponseWriter, r *http.Request) {
	// Extract the ID from the URL (everything after /api/posts/)
	postID := r.URL.Path[len("/api/posts/"):]
	if postID == "" {
		http.Error(w, "Missing post ID", http.StatusBadRequest)
		return
	}

	userID := handlers.GetOptionalUserID(r)
	var p models.Post
	query := `
		SELECT p.id, p.user_id, p.title, p.content, p.created_at, u.nickname,
			COALESCE(pr.likes, 0) AS likes,
			COALESCE(pr.dislikes, 0) AS dislikes,
			COALESCE(ur.reaction, 0) AS user_reaction
		FROM posts p
		JOIN users u ON p.user_id = u.id
		LEFT JOIN (
			SELECT post_id,
				SUM(CASE WHEN reaction = 1 THEN 1 ELSE 0 END) AS likes,
				SUM(CASE WHEN reaction = -1 THEN 1 ELSE 0 END) AS dislikes
			FROM post_reactions
			GROUP BY post_id
		) pr ON pr.post_id = p.id
		LEFT JOIN (
			SELECT post_id, reaction FROM post_reactions WHERE user_id = ?
		) ur ON ur.post_id = p.id
		WHERE p.id = ?
	`
	err := db.DB.QueryRow(query, userID, postID).Scan(
		&p.ID, &p.UserID, &p.Title, &p.Content, &p.CreatedAt, &p.Author, &p.Likes, &p.Dislikes, &p.UserReaction,
	)
	if err == sql.ErrNoRows {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Also fetch the names of all categories linked to this post
	catRows, err := db.DB.Query(`
		SELECT c.id, c.name FROM categories c
		JOIN post_categories pc ON c.id = pc.category_id
		WHERE pc.post_id = ?
	`, postID)
	if err == nil {
		defer catRows.Close()
		for catRows.Next() {
			var c models.Category
			if err := catRows.Scan(&c.ID, &c.Name); err == nil {
				p.Categories = append(p.Categories, c)
			}
		}
	}

	json.NewEncoder(w).Encode(p)
}
