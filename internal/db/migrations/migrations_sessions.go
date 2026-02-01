// FILE: .\internal\db\migrations\migrations_sessions.go
// PURPOSE: DB migration: Migrations Sessions.

package migrations

// createSessionsTable creates the sessions table if it does not exist.
func createSessionsTable() error {
	_, err := dbConn.Exec(`
		CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			token TEXT UNIQUE NOT NULL,
			expires_at DATETIME NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		);`)
	return err
}

