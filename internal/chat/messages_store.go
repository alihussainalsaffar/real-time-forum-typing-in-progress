// FILE: .\internal\chat\messages_store.go
// PURPOSE: Chat: Messages Store.

package chat

import (
	"time"

	"real-time-forum/internal/db"
	"real-time-forum/internal/models"

	"github.com/gofrs/uuid"
)

// SaveMessage inserts a chat message and returns the created model.
func SaveMessage(chatID, senderID, content string) (models.ChatMessage, error) {
	msgID, _ := uuid.NewV4()
	now := time.Now()
	message := models.ChatMessage{
		ID:        msgID.String(),
		ChatID:    chatID,
		SenderID:  senderID,
		Content:   content,
		CreatedAt: now,
		IsRead:    false,
	}

	if _, err := db.DB.Exec(`
		INSERT INTO chat_messages (id, chat_id, sender_id, is_read, content, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, message.ID, message.ChatID, message.SenderID, 0, message.Content, message.CreatedAt); err != nil {
		return message, err
	}

	return message, nil
}

