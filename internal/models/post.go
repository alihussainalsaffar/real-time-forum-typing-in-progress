package models

/**
 * FILE: post.go
 * PURPOSE: Defines the structure of a Forum Post.
 */

import "time"

// Post represents a story or question shared by a user.
type Post struct {
	ID     string `json:"id"`
	UserID string `json:"user_id"`
	// Author is the nickname of the user who created the post.
	Author    string    `json:"author,omitempty"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	Likes     int       `json:"likes"`
	Dislikes  int       `json:"dislikes"`
	// UserReaction is 1 (like), -1 (dislike), or 0 (no reaction).
	UserReaction int `json:"user_reaction"`
	// Categories holds a list of topics associated with this post.
	Categories []Category `json:"categories,omitempty"`
}
