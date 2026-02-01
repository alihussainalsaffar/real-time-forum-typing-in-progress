package post

import (
	"net/http"
	"strconv"
)

// parsePostOffset parses offset query parameter for post listing.
func parsePostOffset(r *http.Request) int {
	offsetStr := r.URL.Query().Get("offset")
	if offsetStr == "" {
		return 0
	}
	if val, err := strconv.Atoi(offsetStr); err == nil {
		return val
	}
	return 0
}
