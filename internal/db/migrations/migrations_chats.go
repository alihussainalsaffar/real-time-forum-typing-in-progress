// FILE: .\internal\db\migrations\migrations_chats.go
// PURPOSE: DB migration: Migrations Chats.

package migrations

// createChatsTable creates the chats table if it does not exist.
func createChatsTable() error {
	_, err := dbConn.Exec(`
		CREATE TABLE IF NOT EXISTS chats (
			id TEXT PRIMARY KEY
		);`)
	return err
}

