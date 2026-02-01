package chat

import (
	"encoding/json"
	"net/http"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/chat"
	"real-time-forum/internal/models"
)

// MarkChatReadHandler handles POST /api/chats/{id}/read: marks messages read and returns summary.
func (h *Handler) MarkChatReadHandler(w http.ResponseWriter, r *http.Request, chatID string) {
	user := r.Context().Value(auth.UserKey).(*models.User)
	if ok, err := chat.IsChatParticipant(chatID, user.ID); err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	} else if !ok {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	if err := chat.MarkChatRead(chatID, user.ID); err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	summary, err := chat.GetChatSummaryForUser(chatID, user.ID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if h != nil && h.Hub != nil {
		msgBytes, _ := json.Marshal(map[string]interface{}{"type": "chat_summary", "payload": summary})
		h.Hub.SendToUsers([]string{user.ID}, msgBytes)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}
