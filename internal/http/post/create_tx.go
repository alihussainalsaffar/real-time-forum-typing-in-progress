// FILE: .\internal\http\post\create_tx.go
// PURPOSE: Post: Create Tx.

package post

import (
	"real-time-forum/internal/db"
	"real-time-forum/internal/models"
)

// createPostAndCategories inserts the post and category links in one transaction.
func createPostAndCategories(post models.Post, categoryIDs []string) error {
	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec("INSERT INTO posts (id, user_id, title, content, created_at) VALUES (?, ?, ?, ?, ?)",
		post.ID, post.UserID, post.Title, post.Content, post.CreatedAt); err != nil {
		tx.Rollback()
		return err
	}
	stmt, err := tx.Prepare("INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)")
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()
	for _, catID := range categoryIDs {
		if _, err := stmt.Exec(post.ID, catID); err != nil {
			tx.Rollback()
			return ErrInvalidCategory
		}
	}
	return tx.Commit()
}

