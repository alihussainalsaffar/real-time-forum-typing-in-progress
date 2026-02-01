package chat

import (
	"database/sql"

	"real-time-forum/internal/models"
)

// scanChatMessages scans rows into chat messages and derives recipients.
func scanChatMessages(rows *sql.Rows, participants map[string]string) ([]models.ChatMessage, error) {
	messages := make([]models.ChatMessage, 0)
	for rows.Next() {
		var msg models.ChatMessage
		var isReadInt int
		var createdAtStr string
		if err := rows.Scan(&msg.ID, &msg.ChatID, &msg.SenderID, &msg.SenderNickname, &isReadInt, &msg.Content, &createdAtStr); err != nil {
			continue
		}
		msg.IsRead = isReadInt == 1
		msg.CreatedAt = ParseDBTimeString(createdAtStr)
		msg.RecipientID = RecipientForParticipants(participants, msg.SenderID)
		messages = append(messages, msg)
	}
	return messages, nil
}
