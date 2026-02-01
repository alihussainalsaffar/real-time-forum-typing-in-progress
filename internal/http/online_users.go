package handlers

/**
 * FILE: online_users.go
 * PURPOSE: Returns online user list for the sidebar.
 */

import (
	"encoding/json"
	"net/http"
	"real-time-forum/internal/ws"
)

// GetOnlineUsersHandler handles GET /api/online-users: returns online user IDs and nicknames.
func GetOnlineUsersHandler(hub *ws.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if hub == nil {
			json.NewEncoder(w).Encode([]ws.OnlineUser{})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(hub.OnlineUsers())
	}
}
