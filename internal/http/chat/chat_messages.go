package chat

import (
	"encoding/json"
	"net/http"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/chat"
	"real-time-forum/internal/models"
)

// GetChatMessagesHandler handles GET /api/chats/{id}/messages: returns chat message list.
func (h *Handler) GetChatMessagesHandler(w http.ResponseWriter, r *http.Request, chatID string) {
	user := r.Context().Value(auth.UserKey).(*models.User)
	if ok, err := chat.IsChatParticipant(chatID, user.ID); err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	} else if !ok {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	messages, err := fetchChatMessages(chatID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}


