package post

import (
	"database/sql"

	"real-time-forum/internal/models"
)

// scanPosts scans SQL rows into a list of Post models.
func scanPosts(rows *sql.Rows) []models.Post {
	posts := make([]models.Post, 0)
	for rows.Next() {
		var p models.Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Content, &p.CreatedAt, &p.Author, &p.Likes, &p.Dislikes, &p.UserReaction); err != nil {
			continue
		}
		posts = append(posts, p)
	}
	return posts
}
