// FILE: .\internal\db\migrations\migrations_post_categories.go
// PURPOSE: DB migration: Migrations Post Categories.

package migrations

// createPostCategoriesTable creates the post_categories table if it does not exist.
func createPostCategoriesTable() error {
	_, err := dbConn.Exec(`
		CREATE TABLE IF NOT EXISTS post_categories (
			post_id TEXT NOT NULL,
			category_id TEXT NOT NULL,
			PRIMARY KEY (post_id, category_id),
			FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
			FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
		);`)
	return err
}

