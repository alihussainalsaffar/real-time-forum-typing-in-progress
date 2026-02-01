// FILE: .\internal\http\comment\create_insert.go
// PURPOSE: Comment: Create Insert.

package comment

import (
	"real-time-forum/internal/db"
	"real-time-forum/internal/models"
)

// insertComment inserts a comment row into the database.
func insertComment(comment models.Comment) error {
	_, err := db.DB.Exec("INSERT INTO comments (id, post_id, user_id, content, created_at) VALUES (?, ?, ?, ?, ?)",
		comment.ID, comment.PostID, comment.UserID, comment.Content, comment.CreatedAt)
	return err
}

