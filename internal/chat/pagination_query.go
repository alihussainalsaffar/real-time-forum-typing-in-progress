package chat

import "time"

// buildMessagesQuery builds SQL and args for chat message pagination.
func buildMessagesQuery(chatID string, cursorTime *time.Time, limit int) (string, []interface{}) {
	query := `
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
	`
	args := []interface{}{chatID}
	if cursorTime != nil {
		query += " AND m.created_at < ? "
		args = append(args, cursorTime.UTC())
	}
	query += " ORDER BY m.created_at DESC, m.id DESC LIMIT ?"
	if limit <= 0 {
		limit = 10
	}
	args = append(args, limit)
	return query, args
}
