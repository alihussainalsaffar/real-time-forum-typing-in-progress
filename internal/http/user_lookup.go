package handlers

import (
	"net/http"
	"real-time-forum/internal/auth"
)

// getOptionalUserID reads session cookie and returns user ID or empty string.
func getOptionalUserID(r *http.Request) string {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return ""
	}

	user, err := auth.GetUserBySessionToken(cookie.Value)
	if err != nil {
		return ""
	}

	return user.ID
}

// GetOptionalUserID reads session cookie and returns user ID or empty string.
func GetOptionalUserID(r *http.Request) string {
	return getOptionalUserID(r)
}
