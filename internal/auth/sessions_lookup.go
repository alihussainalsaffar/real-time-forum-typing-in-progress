package auth

/**
 * FILE: sessions_lookup.go
 * PURPOSE: Fetches and deletes session records.
 */

import (
	"database/sql"
	"real-time-forum/internal/db"
	"real-time-forum/internal/models"
	"time"
)

// GetSessionByToken loads a session by token and rejects expired sessions.
func GetSessionByToken(token string) (*models.Session, error) {
	session := &models.Session{}
	query := `SELECT id, user_id, token, expires_at FROM sessions WHERE token = ?`
	err := db.DB.QueryRow(query, token).Scan(&session.ID, &session.UserID, &session.Token, &session.ExpiresAt)
	if err != nil {
		return nil, err
	}

	// Check if the session has expired (Current time is AFTER expiration time)
	if time.Now().After(session.ExpiresAt) {
		DeleteSession(token) // Cleanup expired session
		return nil, sql.ErrNoRows
	}

	return session, nil
}

// DeleteSession removes a session token from the database.
func DeleteSession(token string) error {
	query := `DELETE FROM sessions WHERE token = ?`
	_, err := db.DB.Exec(query, token)
	return err
}

// DeleteSessionsForUserExcept removes all sessions for a user except the provided token.
func DeleteSessionsForUserExcept(userID, keepToken string) error {
	query := `DELETE FROM sessions WHERE user_id = ? AND token != ?`
	_, err := db.DB.Exec(query, userID, keepToken)
	return err
}
