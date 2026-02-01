package server

/**
 * FILE: forum_routes.go
 * PURPOSE: Registers forum routes for posts and categories.
 */

import (
	"net/http"
	"real-time-forum/internal/auth"
	"real-time-forum/internal/http"
	"real-time-forum/internal/http/comment"
	"real-time-forum/internal/http/post"
	"real-time-forum/internal/http/reaction"
	"strings"
)

// registerForumRoutes registers category, post, comment, and reaction routes; guards write routes with auth.
func registerForumRoutes(mux *http.ServeMux, forumHandler *handlers.WSHandler) {
	// Fetch all available forum categories (e.g., "Programming", "General")
	mux.HandleFunc("/api/categories", handlers.GetCategoriesHandler)

	// Handle /api/posts: GET to see posts, POST to create a new one
	mux.Handle("/api/posts", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			// Only logged-in users can create posts
			auth.AuthMiddleware(post.CreatePostHandler(forumHandler)).ServeHTTP(w, r)
		} else {
			// Anyone can see posts
			post.GetPostsHandler(w, r)
		}
	}))

	// Dynamic forum routes for posts, comments, and reactions
	mux.HandleFunc("/api/posts/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		// If path ends in "/reactions", handle post reaction operations
		if strings.HasSuffix(path, "/reactions") {
			auth.AuthMiddleware(reaction.ReactToPostHandler(forumHandler)).ServeHTTP(w, r)
			return
		}

		// If path ends in "/comments", handle comment operations
		if len(path) > 9 && path[len(path)-9:] == "/comments" {
			if r.Method == http.MethodPost {
				// Create a comment (Auth required)
				auth.AuthMiddleware(comment.CreateCommentHandler(forumHandler)).ServeHTTP(w, r)
			} else {
				// Fetch comments for a post
				comment.GetCommentsHandler(w, r)
			}
			return
		}

		// Otherwise, treat it as a request for a single post detail
		post.GetPostHandler(w, r)
	})
}
