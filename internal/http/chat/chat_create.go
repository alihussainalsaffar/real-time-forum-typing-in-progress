package chat

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/chat"
	"real-time-forum/internal/db"
	"real-time-forum/internal/models"
)

// CreateChatHandler handles POST /api/chats: ensures chat with target and returns summary.
func (h *Handler) CreateChatHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(auth.UserKey).(*models.User)

	var req createChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Nickname) == "" && strings.TrimSpace(req.UserID) == "" {
		http.Error(w, "Nickname required", http.StatusBadRequest)
		return
	}

	target, err := lookupTargetUser(req)
	if err == sql.ErrNoRows {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if target.ID == user.ID {
		http.Error(w, "Cannot start chat with yourself", http.StatusBadRequest)
		return
	}

	chatID, err := chat.EnsureChatBetween(user.ID, target.ID)
	if err != nil {
		http.Error(w, "Failed to create chat", http.StatusInternalServerError)
		return
	}

	summary, err := chat.GetChatSummaryForUser(chatID, user.ID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}

// lookupTargetUser looks up the target user by ID or nickname.
func lookupTargetUser(req createChatRequest) (*models.User, error) {
	target := &models.User{}
	if req.UserID != "" {
		err := db.DB.QueryRow("SELECT id, nickname FROM users WHERE id = ?", req.UserID).Scan(&target.ID, &target.Nickname)
		return target, err
	}
	if strings.TrimSpace(req.Nickname) == "" {
		return nil, sql.ErrNoRows
	}
	err := db.DB.QueryRow("SELECT id, nickname FROM users WHERE nickname = ?", req.Nickname).Scan(&target.ID, &target.Nickname)
	return target, err
}
