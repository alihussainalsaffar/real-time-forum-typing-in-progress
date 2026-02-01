package auth

/**
 * FILE: login.go
 * PURPOSE: Handles user login and session creation.
 */

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/db"
	"real-time-forum/internal/models"
	"real-time-forum/internal/ws"

	"golang.org/x/crypto/bcrypt"
)

// LoginRequest defines the JSON structure sent by the frontend during login.
type LoginRequest struct {
	Identifier string `json:"identifier"` // Can be either Email or Nickname
	Password   string `json:"password"`
}

/**
 * METHOD: LoginHandler
 * PURPOSE: Verifies credentials and starts a session.
 * INPUT: Identifier (Email/Nickname) and Password.
 * OUTPUT: Success message and session cookie.
 */
func LoginHandler(hub *ws.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}
		if msg := validateLoginRequest(&req); msg != "" {
			http.Error(w, msg, http.StatusBadRequest)
			return
		}

		// 1. Find the user in database by Email OR Nickname
		var user models.User
		query := `SELECT id, password FROM users WHERE email = ? OR nickname = ?`
		err := db.DB.QueryRow(query, req.Identifier, req.Identifier).Scan(&user.ID, &user.Password)
		if err == sql.ErrNoRows {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		} else if err != nil {
			http.Error(w, "Server error", http.StatusInternalServerError)
			return
		}

		// 2. SECURITY Check: Compare the hashed password from DB with the provided password.
		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}

		// 3. Create Session
		session, err := auth.CreateSession(user.ID)
		if err != nil {
			http.Error(w, "Failed to create session", http.StatusInternalServerError)
			return
		}

		// 4. Enforce single-session per user (invalidate others).
		_ = auth.DeleteSessionsForUserExcept(user.ID, session.Token)

		// 5. Notify other sessions to refresh (or log out if invalidated).
		if hub != nil {
			msgBytes, _ := json.Marshal(map[string]interface{}{
				"type":    "session_refresh",
				"payload": map[string]string{"reason": "new_login"},
			})
			hub.SendToUserExceptSession(user.ID, session.Token, msgBytes)
		}

		// 6. Set Cookie
		http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    session.Token,
			Expires:  session.ExpiresAt,
			HttpOnly: true,
			Path:     "/",
		})

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "Login successful"})
	}
}
