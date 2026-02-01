package db

import (
	"database/sql"
	"github.com/gofrs/uuid"
)

// insertChatSeed creates a seed chat with two participants and two messages inside a transaction.
func insertChatSeed(userIDs []string) {
	chatID, _ := uuid.NewV4()
	msg1ID, _ := uuid.NewV4()
	msg2ID, _ := uuid.NewV4()

	tx, err := DB.Begin()
	if err != nil {
		return
	}
	if _, err := tx.Exec("INSERT INTO chats (id) VALUES (?)", chatID.String()); err != nil {
		tx.Rollback()
		return
	}
	if err := insertChatParticipantsSeed(tx, chatID.String(), userIDs); err != nil {
		tx.Rollback()
		return
	}
	if err := insertChatMessagesSeed(tx, chatID.String(), userIDs, msg1ID.String(), msg2ID.String()); err != nil {
		tx.Rollback()
		return
	}
	if err := tx.Commit(); err != nil {
	}
}

// insertChatParticipantsSeed inserts two participants for the seed chat.
func insertChatParticipantsSeed(tx *sql.Tx, chatID string, userIDs []string) error {
	if _, err := tx.Exec("INSERT INTO chat_participants (chat_id, user_id) VALUES (?, ?)", chatID, userIDs[0]); err != nil {
		return err
	}
	_, err := tx.Exec("INSERT INTO chat_participants (chat_id, user_id) VALUES (?, ?)", chatID, userIDs[1])
	return err
}


