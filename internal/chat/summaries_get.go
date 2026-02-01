package chat

import (
	"database/sql"

	"real-time-forum/internal/db"
	"real-time-forum/internal/models"
)

// GetChatSummaryForUser loads a chat summary for a specific user.
func GetChatSummaryForUser(chatID, userID string) (models.ChatSummary, error) {
	var summary models.ChatSummary
	var lastMessage sql.NullString
	var lastMessageAt sql.NullTime
	var lastMessageSender sql.NullString
	err := db.DB.QueryRow(`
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
		WHERE c.id = ?
		LIMIT 1
	`, userID, userID, userID, chatID).Scan(
		&summary.ID,
		&summary.ParticipantID,
		&summary.ParticipantNickname,
		&lastMessage,
		&lastMessageAt,
		&lastMessageSender,
		&summary.UnreadCount,
	)
	if err != nil {
		return summary, err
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
	return summary, nil
}
