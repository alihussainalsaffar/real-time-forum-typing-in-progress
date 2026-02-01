// FILE: .\internal\db\migrations\migrations_chat_participants.go
// PURPOSE: DB migration: Migrations Chat Participants.

package migrations

// createChatParticipantsTable creates the chat_participants table if it does not exist.
func createChatParticipantsTable() error {
	_, err := dbConn.Exec(`
		CREATE TABLE IF NOT EXISTS chat_participants (
			chat_id TEXT NOT NULL,
			user_id TEXT NULL,
			PRIMARY KEY (chat_id, user_id),
			FOREIGN KEY (chat_id) REFERENCES chats(id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
		);`)
	return err
}

