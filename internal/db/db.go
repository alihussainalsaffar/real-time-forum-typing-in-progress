package db

/**
 * PACKAGE: db
 * PURPOSE: Manages the database connection and initialization.
 *          It uses SQLite, which is a file-based database (no separate server needed).
 */

import (
	"database/sql"
	"log"
	"real-time-forum/internal/db/migrations"

	// The underscore (_) before the import means we are importing it for its side effects (initializing the driver)
	// without actually using its exported functions directly in this file.
	_ "github.com/mattn/go-sqlite3"
)

// DB is a global variable that holds the database connection pool.
// Other packages will use db.DB to perform queries.
var DB *sql.DB

// InitDB initializes the database connection.
// InitDB opens SQLite DB, enables foreign keys, runs migrations, and seeds data.
func InitDB() {
	var err error
	// Open connection to forum.db file
	DB, err = sql.Open("sqlite3", "./forum.db")
	if err != nil {
		log.Fatal("Could not open database:", err)
	}

	// Ping the database to ensure the connection is actually working
	if err = DB.Ping(); err != nil {
		log.Fatal("Could not ping database:", err)
	}


	// Enable Foreign Keys
	// By default, SQLite doesn't enforce foreign key constraints (e.g., deleting a user doesn't auto-delete their posts).
	// We enable it manually here.
	_, err = DB.Exec("PRAGMA foreign_keys = ON;")
	if err != nil {
		log.Fatal("Could not enable foreign keys:", err)
	}

	// RunMigrations creates the tables if they don't exist
	migrations.RunMigrations(DB)

	// Seed initial data
	SeedCategories()
	SeedChatData()
}

