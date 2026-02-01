// FILE: .\internal\chat\pagination_core.go
// PURPOSE: Chat: Pagination Core.

package chat

import (
	"real-time-forum/internal/db"
	"real-time-forum/internal/models"
)

// paginateMessages executes a paginated chat message query and returns results.
func paginateMessages(chatID string, limit int, cursor string) ([]models.ChatMessage, string, error) {
	cursorTime := resolveCursorTime(cursor)
	query, args := buildMessagesQuery(chatID, cursorTime, limit)
	rows, err := db.DB.Query(query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	participants, err := GetChatParticipants(chatID)
	if err != nil {
		return nil, "", err
	}

	messages, err := scanChatMessages(rows, participants)
	if err != nil {
		return nil, "", err
	}

	nextCursor := ""
	if len(messages) == limit {
		nextCursor = messages[len(messages)-1].ID
	}
	return messages, nextCursor, nil
}

