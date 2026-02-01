// FILE: .\internal\http\chat\chat_types.go
// PURPOSE: Chat: Chat Types.

package chat

import "real-time-forum/internal/models"

type createChatRequest struct {
	Nickname string `json:"nickname"`
	UserID   string `json:"user_id"`
}

type createMessageRequest struct {
	Content string `json:"content"`
}

type chatMessageEvent struct {
	ChatID  string             `json:"chat_id"`
	Message models.ChatMessage `json:"message"`
	Chat    models.ChatSummary `json:"chat"`
}

type messagesResponse struct {
	Messages   []models.ChatMessage `json:"messages"`
	NextCursor string               `json:"next_cursor,omitempty"`
}

type sendMessageRequest struct {
	To   string `json:"to"`
	Body string `json:"body"`
}

