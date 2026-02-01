package models

/**
 * FILE: category.go
 * PURPOSE: Defines the structure for forum categories and their linking to posts.
 */

// Category represents a topic like "Programming" or "General Discussion".
type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// PostCategory is a helper model used to link a Post to a Category
// in a many-to-many relationship (stored in the post_categories pivot table).
type PostCategory struct {
	PostID     string `json:"post_id"`
	CategoryID string `json:"category_id"`
}
