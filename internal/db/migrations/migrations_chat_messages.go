// FILE: .\internal\db\migrations\migrations_chat_messages.go
// PURPOSE: DB migration: Migrations Chat Messages.

package migrations

// createChatMessagesTable creates the chat_messages table if it does not exist.
func createChatMessagesTable() error {
	_, err := dbConn.Exec(`
		CREATE TABLE IF NOT EXISTS chat_messages (
			id TEXT PRIMARY KEY,
			chat_id TEXT NOT NULL,
			sender_id TEXT NOT NULL,
			is_read BOOLEAN DEFAULT 0,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (chat_id) REFERENCES chats(id) ON DELETE CASCADE,
			FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE SET NULL
		);`)
	return err
}

