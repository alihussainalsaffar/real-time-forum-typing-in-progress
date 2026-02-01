// FILE: .\internal\chat\ensure_chat.go
// PURPOSE: Chat: Ensure Chat.

package chat

import (
	"database/sql"
	"errors"

	"real-time-forum/internal/db"

	"github.com/gofrs/uuid"
)

// EnsureChatBetween ensures a chat exists between two users, creating if missing.
func EnsureChatBetween(userID, targetID string) (string, error) {
	if userID == "" || targetID == "" {
		return "", errors.New("missing user ids")
	}

	chatID, err := findExistingChatID(userID, targetID)
	if err != nil {
		return "", err
	}
	if chatID != "" {
		return chatID, nil
	}

	newID, _ := uuid.NewV4()
	chatID = newID.String()
	tx, err := db.DB.Begin()
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec("INSERT INTO chats (id) VALUES (?)", chatID); err != nil {
		tx.Rollback()
		return "", err
	}
	if _, err := tx.Exec("INSERT INTO chat_participants (chat_id, user_id) VALUES (?, ?)", chatID, userID); err != nil {
		tx.Rollback()
		return "", err
	}
	if _, err := tx.Exec("INSERT INTO chat_participants (chat_id, user_id) VALUES (?, ?)", chatID, targetID); err != nil {
		tx.Rollback()
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return chatID, nil
}

// findExistingChatID looks up an existing chat ID between two users.
func findExistingChatID(userID string, targetID string) (string, error) {
	var chatID string
	err := db.DB.QueryRow(`
		SELECT c.id
		FROM chats c
		JOIN chat_participants cp1 ON c.id = cp1.chat_id AND cp1.user_id = ?
		JOIN chat_participants cp2 ON c.id = cp2.chat_id AND cp2.user_id = ?
		LIMIT 1
	`, userID, targetID).Scan(&chatID)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return chatID, err
}

