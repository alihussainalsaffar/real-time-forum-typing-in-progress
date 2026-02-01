package auth

import (
	"net/http"

	"real-time-forum/internal/models"
)

// writeSessionCookie writes the session_token cookie with expiry and HttpOnly.
func writeSessionCookie(w http.ResponseWriter, session *models.Session) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    session.Token,
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Path:     "/",
	})
}
