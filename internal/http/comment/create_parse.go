// FILE: .\internal\http\comment\create_parse.go
// PURPOSE: Comment: Create Parse.

package comment

import "strings"

// parseCommentPostID extracts post ID from /api/posts/{id}/comments path.
func parseCommentPostID(path string) string {
	if !strings.HasPrefix(path, "/api/posts/") || !strings.HasSuffix(path, "/comments") {
		return ""
	}
	postID := strings.TrimSuffix(strings.TrimPrefix(path, "/api/posts/"), "/comments")
	if postID == "" || strings.Contains(postID, "/") {
		return ""
	}
	return postID
}

