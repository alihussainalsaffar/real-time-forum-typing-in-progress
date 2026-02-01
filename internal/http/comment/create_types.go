package comment

// CreateCommentRequest defines the structure of the JSON received from the browser.
type CreateCommentRequest struct {
	Content string `json:"content"`
}
