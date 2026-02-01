// FILE: .\internal\db\migrations\migrations_comments.go
// PURPOSE: DB migration: Migrations Comments.

package migrations

// createCommentsTable creates the comments table if it does not exist.
func createCommentsTable() error {
	_, err := dbConn.Exec(`
		CREATE TABLE IF NOT EXISTS comments (
			id TEXT PRIMARY KEY,
			post_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		);`)
	return err
}

