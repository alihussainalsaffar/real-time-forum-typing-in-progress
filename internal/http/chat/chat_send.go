package chat

import (
	"encoding/json"
	"net/http"
	"strings"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/chat"
	"real-time-forum/internal/models"
)

// ChatSendHandler handles POST /api/chat/send: saves message and WS-broadcasts to participants.
func (h *Handler) ChatSendHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	user := r.Context().Value(auth.UserKey).(*models.User)

	var req sendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}
	req.Body = strings.TrimSpace(req.Body)
	if req.To == "" || req.Body == "" {
		http.Error(w, "Missing recipient or body", http.StatusBadRequest)
		return
	}

	chatID, err := chat.EnsureChatBetween(user.ID, req.To)
	if err != nil {
		http.Error(w, "Failed to create chat", http.StatusInternalServerError)
		return
	}

	message, err := chat.SaveMessage(chatID, user.ID, req.Body)
	if err != nil {
		http.Error(w, "Failed to send message", http.StatusInternalServerError)
		return
	}
	message.SenderNickname = user.Nickname

	participants, err := chat.GetChatParticipants(chatID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	for id := range participants {
		if id != message.SenderID {
			message.RecipientID = id
		}
		summary, err := chat.GetChatSummaryForUser(chatID, id)
		if err != nil {
			continue
		}
		payload := chatMessageEvent{ChatID: chatID, Message: message, Chat: summary}
		msgBytes, _ := json.Marshal(map[string]interface{}{"type": "message", "payload": payload})
		summaryBytes, _ := json.Marshal(map[string]interface{}{"type": "chat_summary", "payload": summary})
		if h != nil && h.Hub != nil {
			h.Hub.SendToUsers([]string{id}, msgBytes)
			h.Hub.SendToUsers([]string{id}, summaryBytes)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(message)
}


