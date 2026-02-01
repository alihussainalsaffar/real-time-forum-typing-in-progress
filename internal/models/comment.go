package models

/**
 * FILE: comment.go
 * PURPOSE: Defines the structure of a reply (comment) on a post.
 */

import "time"

// Comment represents a user's reply to a specific post.
type Comment struct {
	ID        string    `json:"id"`
	PostID    string    `json:"post_id"` // Links the comment to a Post
	UserID    string    `json:"user_id"` // Links the comment to a User
	Author    string    `json:"author,omitempty"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	Likes     int       `json:"likes"`
	Dislikes  int       `json:"dislikes"`
	// UserReaction is 1 (like), -1 (dislike), or 0 (no reaction).
	UserReaction int `json:"user_reaction"`
}
