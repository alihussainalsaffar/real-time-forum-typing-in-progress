// FILE: .\internal\chat\pagination_between.go
// PURPOSE: Chat: Pagination Between.

package chat

import "real-time-forum/internal/models"

// PaginateMessagesBetween paginates messages between two users using cursor/limit.
func PaginateMessagesBetween(userID, targetID string, limit int, cursor string) ([]models.ChatMessage, string, error) {
	chatID, err := EnsureChatBetween(userID, targetID)
	if err != nil {
		return nil, "", err
	}

	ok, err := IsChatParticipant(chatID, userID)
	if err != nil {
		return nil, "", err
	}
	if !ok {
		return nil, "", ErrNotParticipant
	}

	return paginateMessages(chatID, limit, cursor)
}

