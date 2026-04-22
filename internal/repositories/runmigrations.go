package repositories

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

// RunMigrations applies any pending SQL migration files found in dir, in sorted order.
func RunMigrations(db *sql.DB, dir string) error {
	if _, err := db.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		return fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	// Create a tracking table so each migration only runs once
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			id TEXT PRIMARY KEY);`)
	if err != nil {
		return fmt.Errorf("❌ unable to create 'schema_migrations' table: %w", err)
	}

	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		return err
	}
	sort.Strings(files)

	for _, file := range files {
		filename := filepath.Base(file)
		id := strings.Split(filename, "_")[0] // e.g. "001" from "001_create_tables.sql"

		// Skip migrations that have already been applied
		var exists int
		err = db.QueryRow(`SELECT 1 FROM schema_migrations WHERE id = ?`, id).Scan(&exists)
		if err == sql.ErrNoRows {
			log.Println("Applying migration:", filename)

			content, err := os.ReadFile(file)
			if err != nil {
				return err
			}

			// Run the migration in a transaction for atomicity
			tx, err := db.Begin()
			if err != nil {
				return err
			}
			_, err = tx.Exec(string(content))
			if err != nil {
				if rbErr := tx.Rollback(); rbErr != nil {
					return fmt.Errorf("migration failed: %v, rollback failed: %v", err, rbErr)
				}
				return err
			}

			// Record the migration as applied
			_, err = tx.Exec(`INSERT INTO schema_migrations (id) VALUES (?)`, id)
			if err != nil {
				tx.Rollback()
				return err
			}

			err = tx.Commit()
			if err != nil {
				return err
			}

			log.Println("✅ migration applied:", filename)
		} else if err != nil {
			return fmt.Errorf("checking migration status for %s failed: %w", filename, err)
		} else {
			log.Println("migration already applied:", filename)
		}

	}

	return nil
}
