// FILE: .\internal\db\migrations\migrations_comment_reactions.go
// PURPOSE: DB migration: Migrations Comment Reactions.

package migrations

// createCommentReactionsTable creates the comment_reactions table if it does not exist.
func createCommentReactionsTable() error {
	_, err := dbConn.Exec(`
		CREATE TABLE IF NOT EXISTS comment_reactions (
			comment_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			reaction INTEGER NOT NULL CHECK (reaction IN (1, -1)),
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (comment_id, user_id),
			FOREIGN KEY (comment_id) REFERENCES comments(id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		);`)
	return err
}

