package chat

import (
	"net/http"
	"strings"
)

// ChatsHandler handles /api/chats (GET): returns chat summaries.
func (h *Handler) ChatsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetChatsHandler(w, r)
	case http.MethodPost:
		h.CreateChatHandler(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// ChatDetailHandler handles /api/chats/{id}: routes to list or create messages.
func (h *Handler) ChatDetailHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/chats/")
	parts := strings.SplitN(path, "/", 2)
	if len(parts) == 0 || parts[0] == "" {
		http.Error(w, "Missing chat ID", http.StatusBadRequest)
		return
	}
	chatID := parts[0]
	if len(parts) == 1 {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	switch parts[1] {
	case "messages":
		if r.Method == http.MethodGet {
			h.GetChatMessagesHandler(w, r, chatID)
			return
		}
		if r.Method == http.MethodPost {
			h.CreateChatMessageHandler(w, r, chatID)
			return
		}
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	case "read":
		if r.Method == http.MethodPost {
			h.MarkChatReadHandler(w, r, chatID)
			return
		}
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	default:
		http.Error(w, "Not found", http.StatusNotFound)
	}
}
