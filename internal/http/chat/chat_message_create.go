package chat

import (
	"encoding/json"
	"net/http"
	"strings"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/chat"
	"real-time-forum/internal/models"
)

// CreateChatMessageHandler handles POST /api/chats/{id}/messages: saves message and WS-broadcasts.
func (h *Handler) CreateChatMessageHandler(w http.ResponseWriter, r *http.Request, chatID string) {
	user := r.Context().Value(auth.UserKey).(*models.User)
	if ok, err := chat.IsChatParticipant(chatID, user.ID); err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	} else if !ok {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	var req createMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Content) == "" {
		http.Error(w, "Message content required", http.StatusBadRequest)
		return
	}

	message, err := chat.SaveMessage(chatID, user.ID, req.Content)
	if err != nil {
		http.Error(w, "Failed to send message", http.StatusInternalServerError)
		return
	}
	message.SenderNickname = user.Nickname

	participants, err := chat.GetChatParticipants(chatID)
	if err == nil && h != nil && h.Hub != nil {
		for participantID := range participants {
			summary, err := chat.GetChatSummaryForUser(chatID, participantID)
			if err != nil {
				continue
			}
			if participantID != message.SenderID {
				message.RecipientID = participantID
			}
			payload := chatMessageEvent{ChatID: chatID, Message: message, Chat: summary}
			msgBytes, _ := json.Marshal(map[string]interface{}{"type": "message", "payload": payload})
			summaryBytes, _ := json.Marshal(map[string]interface{}{"type": "chat_summary", "payload": summary})
			h.Hub.SendToUsers([]string{participantID}, msgBytes)
			h.Hub.SendToUsers([]string{participantID}, summaryBytes)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(message)
}
