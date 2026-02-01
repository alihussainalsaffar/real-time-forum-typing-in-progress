package chat

import (
	"database/sql"

	"real-time-forum/internal/db"
	"real-time-forum/internal/models"
)

// ListChatSummaries lists chat summaries with last message and unread counts.
func ListChatSummaries(userID string) ([]models.ChatSummary, error) {
	rows, err := db.DB.Query(`
		SELECT c.id,
			u.id,
			u.nickname,
			m.content,
			m.created_at,
			m.sender_id,
			(
				SELECT COUNT(*)
				FROM chat_messages cm
				WHERE cm.chat_id = c.id AND cm.sender_id != ? AND cm.is_read = 0
			) AS unread_count
		FROM chats c
		JOIN chat_participants cp_self ON c.id = cp_self.chat_id AND cp_self.user_id = ?
		JOIN chat_participants cp_other ON c.id = cp_other.chat_id AND cp_other.user_id != ?
		JOIN users u ON cp_other.user_id = u.id
		LEFT JOIN chat_messages m ON m.id = (
			SELECT id FROM chat_messages
			WHERE chat_id = c.id
			ORDER BY created_at DESC
			LIMIT 1
		)
		ORDER BY (m.created_at IS NULL) ASC, m.created_at DESC, u.nickname COLLATE NOCASE ASC
	`, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	chats := make([]models.ChatSummary, 0)
	for rows.Next() {
		var summary models.ChatSummary
		var lastMessage sql.NullString
		var lastMessageAt sql.NullTime
		var lastMessageSender sql.NullString
		if err := rows.Scan(
			&summary.ID,
			&summary.ParticipantID,
			&summary.ParticipantNickname,
			&lastMessage,
			&lastMessageAt,
			&lastMessageSender,
			&summary.UnreadCount,
		); err != nil {
			continue
		}
		if lastMessage.Valid {
			summary.LastMessage = lastMessage.String
		}
		if lastMessageAt.Valid {
			t := lastMessageAt.Time
			summary.LastMessageAt = &t
		}
		if lastMessageSender.Valid {
			summary.LastMessageSenderID = lastMessageSender.String
		}
		chats = append(chats, summary)
	}
	return chats, nil
}
