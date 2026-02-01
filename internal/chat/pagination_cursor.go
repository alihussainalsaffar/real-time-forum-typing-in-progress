package chat

import (
	"time"

	"real-time-forum/internal/db"
)

// resolveCursorTime resolves a cursor message ID to its timestamp.
func resolveCursorTime(cursor string) *time.Time {
	if cursor == "" {
		return nil
	}
	var ts time.Time
	if err := db.DB.QueryRow("SELECT created_at FROM chat_messages WHERE id = ?", cursor).Scan(&ts); err != nil {
		return nil
	}
	t := ts.UTC()
	return &t
}
