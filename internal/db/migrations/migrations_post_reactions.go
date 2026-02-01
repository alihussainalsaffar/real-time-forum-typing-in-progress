// FILE: .\internal\db\migrations\migrations_post_reactions.go
// PURPOSE: DB migration: Migrations Post Reactions.

package migrations

// createPostReactionsTable creates the post_reactions table if it does not exist.
func createPostReactionsTable() error {
	_, err := dbConn.Exec(`
		CREATE TABLE IF NOT EXISTS post_reactions (
			post_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			reaction INTEGER NOT NULL CHECK (reaction IN (1, -1)),
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (post_id, user_id),
			FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		);`)
	return err
}

