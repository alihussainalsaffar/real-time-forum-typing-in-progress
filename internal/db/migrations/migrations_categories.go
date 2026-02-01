// FILE: .\internal\db\migrations\migrations_categories.go
// PURPOSE: DB migration: Migrations Categories.

package migrations

// createCategoriesTable creates the categories table if it does not exist.
func createCategoriesTable() error {
	_, err := dbConn.Exec(`
		CREATE TABLE IF NOT EXISTS categories (
			id TEXT PRIMARY KEY,
			name TEXT UNIQUE NOT NULL
		);`)
	return err
}

