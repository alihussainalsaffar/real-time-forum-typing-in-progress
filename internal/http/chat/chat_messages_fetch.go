// FILE: .\internal\http\chat\chat_messages_fetch.go
// PURPOSE: Chat: Chat Messages Fetch.

package chat

import (
	"real-time-forum/internal/chat"
	"real-time-forum/internal/db"
	"real-time-forum/internal/models"
)

// fetchChatMessages loads chat messages for a chat ID.
func fetchChatMessages(chatID string) ([]models.ChatMessage, error) {
	participants, err := chat.GetChatParticipants(chatID)
	if err != nil {
		return nil, err
	}

	rows, err := db.DB.Query(`
		SELECT m.id,
			m.chat_id,
			m.sender_id,
			COALESCE(u.nickname, ''),
			CAST(m.is_read AS INTEGER),
			m.content,
			CAST(m.created_at AS TEXT)
		FROM chat_messages m
		LEFT JOIN users u ON m.sender_id = u.id
		WHERE m.chat_id = ?
		ORDER BY m.created_at ASC
		LIMIT 200
	`, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := make([]models.ChatMessage, 0)
	for rows.Next() {
		var msg models.ChatMessage
		var isReadInt int
		var createdAtStr string
		if err := rows.Scan(&msg.ID, &msg.ChatID, &msg.SenderID, &msg.SenderNickname, &isReadInt, &msg.Content, &createdAtStr); err != nil {
			continue
		}
		msg.IsRead = isReadInt == 1
		msg.CreatedAt = chat.ParseDBTimeString(createdAtStr)
		msg.RecipientID = chat.RecipientForParticipants(participants, msg.SenderID)
		messages = append(messages, msg)
	}
	return messages, nil
}

