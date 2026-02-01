package auth

/**
 * FILE: sessions_create.go
 * PURPOSE: Creates login sessions.
 */

import (
	"real-time-forum/internal/db"
	"real-time-forum/internal/models"
	"time"

	"github.com/gofrs/uuid"
)

// CreateSession creates a new session row with UUID token and 24h expiry.
func CreateSession(userID string) (*models.Session, error) {
	// Generate a unique random string (UUID v4)
	token, err := uuid.NewV4()
	if err != nil {
		return nil, err
	}

	session := &models.Session{
		ID:        token.String(),
		UserID:    userID,
		Token:     token.String(),
		ExpiresAt: time.Now().Add(24 * time.Hour), // Logs the user out automatically after 24 hours
	}

	query := `INSERT INTO sessions (id, user_id, token, expires_at) VALUES (?, ?, ?, ?)`
	_, err = db.DB.Exec(query, session.ID, session.UserID, session.Token, session.ExpiresAt)
	if err != nil {
		return nil, err
	}

	return session, nil
}
