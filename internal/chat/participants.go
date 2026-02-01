package chat

import "real-time-forum/internal/db"

// IsChatParticipant checks whether a user is a participant in a chat.
func IsChatParticipant(chatID string, userID string) (bool, error) {
	var count int
	if err := db.DB.QueryRow(`
		SELECT COUNT(*)
		FROM chat_participants
		WHERE chat_id = ? AND user_id = ?
	`, chatID, userID).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetChatParticipants returns participant IDs for a chat.
func GetChatParticipants(chatID string) (map[string]string, error) {
	rows, err := db.DB.Query(`
		SELECT u.id, u.nickname
		FROM chat_participants cp
		JOIN users u ON cp.user_id = u.id
		WHERE cp.chat_id = ?
	`, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	participants := make(map[string]string)
	for rows.Next() {
		var id string
		var nickname string
		if err := rows.Scan(&id, &nickname); err != nil {
			continue
		}
		participants[id] = nickname
	}
	return participants, nil
}
