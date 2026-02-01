// FILE: .\internal\db\migrations\migrations_posts.go
// PURPOSE: DB migration: Migrations Posts.

package migrations

// createPostsTable creates the posts table if it does not exist.
func createPostsTable() error {
	_, err := dbConn.Exec(`
		CREATE TABLE IF NOT EXISTS posts (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			title TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		);`)
	return err
}

