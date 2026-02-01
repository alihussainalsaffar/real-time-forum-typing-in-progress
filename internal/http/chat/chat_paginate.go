package chat

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/chat"
	"real-time-forum/internal/models"
)

// ChatMessagesHandler handles GET /api/chat/messages: returns messages + next_cursor JSON.
func (h *Handler) ChatMessagesHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(auth.UserKey).(*models.User)
	targetID := strings.TrimSpace(r.URL.Query().Get("with"))
	chatIDParam := strings.TrimSpace(r.URL.Query().Get("chat_id"))
	if targetID == "" && chatIDParam == "" {
		http.Error(w, "Missing chat_id or target user", http.StatusBadRequest)
		return
	}

	limit := 10 // default page size for chat history
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 50 {
			limit = v
		}
	}
	cursor := r.URL.Query().Get("cursor")

	var messages []models.ChatMessage
	var nextCursor string
	var err error
	var chatID string

	if chatIDParam != "" {
		chatID = chatIDParam
		messages, nextCursor, err = chat.PaginateMessagesByChat(chatIDParam, user.ID, limit, cursor)
	} else {
		messages, nextCursor, err = chat.PaginateMessagesBetween(user.ID, targetID, limit, cursor)
		if err == nil {
			chatID, _ = chat.EnsureChatBetween(user.ID, targetID)
		}
	}

	if err != nil {
		if errors.Is(err, chat.ErrNotParticipant) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if chatID != "" {
		_ = chat.MarkChatRead(chatID, user.ID)
	}

	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	resp := messagesResponse{Messages: messages, NextCursor: nextCursor}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
