package comment

/**
 * FILE: list.go
 * PURPOSE: Fetches comments for a specific post.
 */

import (
	handlers "real-time-forum/internal/http"
	"encoding/json"
	"net/http"
	"real-time-forum/internal/db"
	"real-time-forum/internal/models"
)

/**
 * METHOD: GetCommentsHandler
 * PURPOSE: Fetches all comments for a specific post.
 * OUTPUT: JSON list of Comment objects.
 */
func GetCommentsHandler(w http.ResponseWriter, r *http.Request) {
	// Extract PostID from URL
	postID := r.URL.Path[len("/api/posts/") : len(r.URL.Path)-len("/comments")]

	userID := handlers.GetOptionalUserID(r)
	// Query database and JOIN with 'users' to get the author's nickname
	rows, err := db.DB.Query(`
		SELECT c.id, c.post_id, c.user_id, c.content, c.created_at, u.nickname,
			COALESCE(cr.likes, 0) AS likes,
			COALESCE(cr.dislikes, 0) AS dislikes,
			COALESCE(ur.reaction, 0) AS user_reaction
		FROM comments c
		JOIN users u ON c.user_id = u.id
		LEFT JOIN (
			SELECT comment_id,
				SUM(CASE WHEN reaction = 1 THEN 1 ELSE 0 END) AS likes,
				SUM(CASE WHEN reaction = -1 THEN 1 ELSE 0 END) AS dislikes
			FROM comment_reactions
			GROUP BY comment_id
		) cr ON cr.comment_id = c.id
		LEFT JOIN (
			SELECT comment_id, reaction FROM comment_reactions WHERE user_id = ?
		) ur ON ur.comment_id = c.id
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC
	`, userID, postID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	comments := make([]models.Comment, 0)
	for rows.Next() {
		var c models.Comment
		err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Content, &c.CreatedAt, &c.Author, &c.Likes, &c.Dislikes, &c.UserReaction)
		if err == nil {
			comments = append(comments, c)
		}
	}

	json.NewEncoder(w).Encode(comments)
}
