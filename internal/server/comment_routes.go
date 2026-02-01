package server

/**
 * FILE: comment_routes.go
 * PURPOSE: Registers comment reaction routes.
 */

import (
	"net/http"
	"real-time-forum/internal/auth"
	"real-time-forum/internal/http"
	"real-time-forum/internal/http/reaction"
	"strings"
)

// registerCommentRoutes registers comment reaction routes under /api/comments/.
func registerCommentRoutes(mux *http.ServeMux, forumHandler *handlers.WSHandler) {
	mux.HandleFunc("/api/comments/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasSuffix(path, "/reactions") {
			auth.AuthMiddleware(reaction.ReactToCommentHandler(forumHandler)).ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
	})
}
