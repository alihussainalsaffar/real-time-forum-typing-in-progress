package auth

/**
 * FILE: logout.go
 * PURPOSE: Handles user logout and session cleanup.
 */

import (
	"encoding/json"
	"net/http"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/ws"
)

/**
 * METHOD: LogoutHandler
 * PURPOSE: Destroys the user session.
 */
func LogoutHandler(hub *ws.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. Get the session cookie
		cookie, err := r.Cookie("session_token")
		if err != nil {
			http.Error(w, "No session found", http.StatusBadRequest)
			return
		}

		userID := ""
		if user, err := auth.GetUserBySessionToken(cookie.Value); err == nil && user != nil {
			userID = user.ID
		}

		// 2. Delete from database
		auth.DeleteSession(cookie.Value)

		// 3. Notify other tabs/devices for this user to log out in real time.
		if hub != nil && userID != "" {
			msgBytes, _ := json.Marshal(map[string]interface{}{
				"type":    "session_logout",
				"payload": map[string]string{"reason": "logout"},
			})
			hub.SendToUsers([]string{userID}, msgBytes)
		}

		// 4. Tell the browser to delete the cookie (MaxAge: -1)
		http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    "",
			MaxAge:   -1,
			HttpOnly: true,
			Path:     "/",
		})

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "Logged out successfully"})
	}
}
