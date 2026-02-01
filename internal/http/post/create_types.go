package post

// CreatePostRequest defines the expected JSON structure when a user creates a post.
type CreatePostRequest struct {
	Title       string   `json:"title"`
	Content     string   `json:"content"`
	CategoryIDs []string `json:"category_ids"`
}
