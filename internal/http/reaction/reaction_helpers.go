package reaction

import (
	"encoding/json"
	"net/http"
	"strings"
)

// decodeReactionRequest parses reaction JSON body into a request struct.
func decodeReactionRequest(r *http.Request) (reactionRequest, error) {
	var req reactionRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	return req, err
}

// isValidReaction validates reaction value is 1 or -1.
func isValidReaction(value int) bool {
	return value == 1 || value == -1
}

// parseReactionTarget extracts target ID from /reactions URL path.
func parseReactionTarget(path string, prefix string) string {
	if !strings.HasSuffix(path, "/reactions") {
		return ""
	}
	target := strings.TrimSuffix(strings.TrimPrefix(path, prefix), "/reactions")
	if target == "" || strings.Contains(target, "/") {
		return ""
	}
	return target
}
