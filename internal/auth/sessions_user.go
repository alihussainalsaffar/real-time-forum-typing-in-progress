package auth

/**
 * FILE: sessions_user.go
 * PURPOSE: Resolves users from session tokens.
 */

import (
	"real-time-forum/internal/db"
	"real-time-forum/internal/models"
)

// GetUserBySessionToken resolves a User by session token via the sessions table.
func GetUserBySessionToken(token string) (*models.User, error) {
	// 1. Get the session info
	session, err := GetSessionByToken(token)
	if err != nil {
		return nil, err
	}

	// 2. Use the user_id from the session to fetch the User details
	user := &models.User{}
	query := `SELECT id, nickname, age, gender, first_name, last_name, email, created_at FROM users WHERE id = ?`
	err = db.DB.QueryRow(query, session.UserID).Scan(
		&user.ID, &user.Nickname, &user.Age, &user.Gender,
		&user.FirstName, &user.LastName, &user.Email, &user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}
