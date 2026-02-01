package chat

import (
	"encoding/json"
	"net/http"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/chat"
	"real-time-forum/internal/models"
)

// GetChatsHandler handles GET /api/chats: returns chat summaries for the user.
func (h *Handler) GetChatsHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(auth.UserKey).(*models.User)
	chats, err := chat.ListChatSummaries(user.ID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	applyPresenceSummaries(h, chats)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(chats)
}

// ChatUsersHandler handles GET /api/chat/users: returns chat summaries with presence.
func (h *Handler) ChatUsersHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(auth.UserKey).(*models.User)
	chats, err := chat.ListChatSummaries(user.ID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	applyPresenceSummaries(h, chats)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(chats)
}
