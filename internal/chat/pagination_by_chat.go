// FILE: .\internal\chat\pagination_by_chat.go
// PURPOSE: Chat: Pagination By Chat.

package chat

import "real-time-forum/internal/models"

// PaginateMessagesByChat paginates messages for a chat ID using cursor/limit.
func PaginateMessagesByChat(chatID, userID string, limit int, cursor string) ([]models.ChatMessage, string, error) {
	ok, err := IsChatParticipant(chatID, userID)
	if err != nil {
		return nil, "", err
	}
	if !ok {
		return nil, "", ErrNotParticipant
	}

	return paginateMessages(chatID, limit, cursor)
}

