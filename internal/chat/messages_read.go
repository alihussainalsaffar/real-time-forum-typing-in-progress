// FILE: .\internal\chat\messages_read.go
// PURPOSE: Chat: Messages Read.

package chat

import "real-time-forum/internal/db"

// MarkChatRead marks unread messages in a chat as read for a user.
func MarkChatRead(chatID, userID string) error {
	_, err := db.DB.Exec(`
		UPDATE chat_messages
		SET is_read = 1
		WHERE chat_id = ? AND sender_id != ? AND is_read = 0
	`, chatID, userID)
	return err
}

