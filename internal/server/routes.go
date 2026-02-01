package server

/**
 * FILE: routes.go
 * PURPOSE: Registers all HTTP routes for the backend server.
 */

import (
	"net/http"
	"real-time-forum/internal/auth"
	"real-time-forum/internal/http"
	"real-time-forum/internal/http/chat"
	"real-time-forum/internal/ws"
)

// RegisterRoutes registers auth, ws, forum, chat, and static routes on the mux.
func RegisterRoutes(mux *http.ServeMux, hub *ws.Hub, forumHandler *handlers.WSHandler, chatHandler *chat.Handler) {
	registerAuthRoutes(mux, hub)
	registerWebsocketRoutes(mux, hub)
	registerForumRoutes(mux, forumHandler)
	registerCommentRoutes(mux, forumHandler)
	registerChatRoutes(mux, chatHandler)
	mux.Handle("/api/online-users", auth.AuthMiddleware(http.HandlerFunc(handlers.GetOnlineUsersHandler(hub))))
	registerStaticRoutes(mux)
}
