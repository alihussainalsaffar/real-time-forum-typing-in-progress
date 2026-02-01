package models

/**
 * FILE: user.go
 * PURPOSE: Defines the data structure for users and their login sessions.
 */

import (
	"time"
)

// User represents a single registered account in our forum.
type User struct {
	ID        string `json:"id"`
	Nickname  string `json:"nickname"`
	Age       int    `json:"age"`
	Gender    string `json:"gender"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	// The `json:"-"` tag means this field will be EXCLUDED when
	// we convert the struct to JSON (Security: never send passwords to the browser).
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

// Session represents a logged-in state for a user.
// It maps a unique 'Token' to a 'UserID'.
type Session struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}
