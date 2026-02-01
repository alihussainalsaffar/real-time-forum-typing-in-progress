// FILE: .\internal\db\migrations\migrations_chat_indexes.go
// PURPOSE: DB migration: Migrations Chat Indexes.

package migrations

// createChatMessagesIndexes creates indexes to speed up chat message queries.
func createChatMessagesIndexes() error {
	if _, err := dbConn.Exec(`
		CREATE INDEX IF NOT EXISTS idx_chat_messages_chat_created
		ON chat_messages (chat_id, created_at DESC);`); err != nil {
		return err
	}
	_, err := dbConn.Exec(`
		CREATE INDEX IF NOT EXISTS idx_chat_messages_sender_created
		ON chat_messages (sender_id, created_at DESC);`)
	return err
}

