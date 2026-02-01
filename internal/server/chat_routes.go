package server

/**
 * FILE: chat_routes.go
 * PURPOSE: Registers chat routes.
 */

import (
	"net/http"
	"real-time-forum/internal/auth"
	"real-time-forum/internal/http/chat"
)

// registerChatRoutes registers chat APIs under /api/chat* with auth middleware.
func registerChatRoutes(mux *http.ServeMux, chatHandler *chat.Handler) {
	// Chat routes.
	mux.Handle("/api/chats", auth.AuthMiddleware(http.HandlerFunc(chatHandler.ChatsHandler)))
	mux.Handle("/api/chats/", auth.AuthMiddleware(http.HandlerFunc(chatHandler.ChatDetailHandler)))
	mux.Handle("/api/chat/users", auth.AuthMiddleware(http.HandlerFunc(chatHandler.ChatUsersHandler)))
	mux.Handle("/api/chat/messages", auth.AuthMiddleware(http.HandlerFunc(chatHandler.ChatMessagesHandler)))
	mux.Handle("/api/chat/send", auth.AuthMiddleware(http.HandlerFunc(chatHandler.ChatSendHandler)))
}
