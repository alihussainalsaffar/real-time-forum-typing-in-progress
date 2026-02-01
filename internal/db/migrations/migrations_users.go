// FILE: .\internal\db\migrations\migrations_users.go
// PURPOSE: DB migration: Migrations Users.

package migrations

// createUsersTable creates the users table if it does not exist.
func createUsersTable() error {
	_, err := dbConn.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			nickname TEXT UNIQUE NOT NULL,
			age INTEGER,
			gender TEXT,
			first_name TEXT,
			last_name TEXT,
			email TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`)
	return err
}

