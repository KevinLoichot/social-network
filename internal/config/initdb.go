package config

import (
	"database/sql"
	"social-network/internal/repositories"
	"os"

	"log"

	_ "github.com/mattn/go-sqlite3"
)

// InitDB opens the SQLite database, verifies the connection, and runs pending migrations.
func InitDB() *sql.DB {
	// Open the database connection
	dbPath := os.Getenv("SOCIAL_NETWORK_DB_PATH")
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatal("❌ error opening database:", err)
	}
	// Verify the connection is alive
	if err = db.Ping(); err != nil {
		log.Fatal("❌ error connecting to database:", err)
	}
	// Run pending SQL migrations
	if err := repositories.RunMigrations(db, "migrations"); err != nil {
		log.Fatal("❌ error migrating:", err)
	}
	return db
}
