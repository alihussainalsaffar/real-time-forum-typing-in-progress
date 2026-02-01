package db

import (
	"database/sql"
	"time"
)

// insertChatMessagesSeed inserts the seed chat messages with timestamps.
func insertChatMessagesSeed(tx *sql.Tx, chatID string, userIDs []string, msg1ID string, msg2ID string) error {
	now := time.Now()
	if err := insertSeedMessage(tx, msg1ID, chatID, userIDs[0], 1, "Hey! Welcome to the chat.", now.Add(-2*time.Minute)); err != nil {
		return err
	}
	return insertSeedMessage(tx, msg2ID, chatID, userIDs[1], 0, "Thanks! This looks great.", now.Add(-1*time.Minute))
}

// insertSeedMessage inserts a single chat message row for seeding.
func insertSeedMessage(tx *sql.Tx, msgID, chatID, senderID string, isRead int, content string, createdAt time.Time) error {
	_, err := tx.Exec(`
		INSERT INTO chat_messages (id, chat_id, sender_id, is_read, content, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, msgID, chatID, senderID, isRead, content, createdAt)
	return err
}
