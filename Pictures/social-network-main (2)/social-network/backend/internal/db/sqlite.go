package db

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

// SQLiteConfig holds the pieces we need for connecting.
// We can extend it later (pragmas, busy timeout, etc.).
type SQLiteConfig struct {
	Path string
}

// OpenSQLite opens a connection and pings it to ensure the file is reachable.
func OpenSQLite(cfg SQLiteConfig) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?_foreign_keys=on", cfg.Path)

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	log.Printf("connected to sqlite database at %s", cfg.Path)
	return db, nil
}

// ApplySQLiteMigrations runs .sql files in the supplied path.
func ApplySQLiteMigrations(db *sql.DB, migrationsPath string) error {
	if err := ensureMigrationsTable(db); err != nil {
		return err
	}

	entries, err := os.ReadDir(migrationsPath)
	if err != nil {
		return fmt.Errorf("reading migrations directory: %w", err)
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".up.sql") {
			files = append(files, name)
		}
	}

	sort.Strings(files)

	for _, file := range files {
		migrationName := strings.TrimSuffix(file, ".up.sql")

		done, err := migrationApplied(db, migrationName)
		if err != nil {
			return err
		}
		if done {
			continue
		}

		fullPath := filepath.Join(migrationsPath, file)
		contents, err := ioutil.ReadFile(fullPath)
		if err != nil {
			return fmt.Errorf("reading migration %s: %w", file, err)
		}

		if _, err := db.Exec(string(contents)); err != nil {
			return fmt.Errorf("applying migration %s: %w", file, err)
		}

		if err := recordMigration(db, migrationName); err != nil {
			return err
		}

		log.Printf("applied migration %s", migrationName)
	}

	return nil
}

func ensureMigrationsTable(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}

func migrationApplied(db *sql.DB, name string) (bool, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(1) FROM schema_migrations WHERE name = ?", name).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func recordMigration(db *sql.DB, name string) error {
	_, err := db.Exec("INSERT INTO schema_migrations(name) VALUES (?)", name)
	return err
}
