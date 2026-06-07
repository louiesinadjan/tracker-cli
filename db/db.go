// Package db handles SQLite persistence for tracker.
package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// Store wraps the SQLite connection.
type Store struct {
	db *sql.DB
}

// Open opens (or creates) the SQLite database at path and initialises the schema.
func Open(path string) (*Store, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	conn.SetMaxOpenConns(1) // SQLite is single-writer

	s := &Store{db: conn}
	if err := s.migrate(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	if err := s.seed(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("seed: %w", err)
	}
	return s, nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	stmts := []string{
		`PRAGMA foreign_keys = ON`,
		`CREATE TABLE IF NOT EXISTS statuses (
			id    INTEGER PRIMARY KEY AUTOINCREMENT,
			name  TEXT NOT NULL UNIQUE,
			color TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS applications (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			company      TEXT NOT NULL,
			role         TEXT NOT NULL,
			status_id    INTEGER REFERENCES statuses(id),
			date_applied TEXT NOT NULL,
			url          TEXT NOT NULL DEFAULT '',
			notes        TEXT NOT NULL DEFAULT '',
			created_at   TEXT NOT NULL,
			updated_at   TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS custom_fields (
			id   INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			type TEXT NOT NULL DEFAULT 'text'
		)`,
		`CREATE TABLE IF NOT EXISTS application_fields (
			application_id INTEGER NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
			field_id       INTEGER NOT NULL REFERENCES custom_fields(id) ON DELETE CASCADE,
			value          TEXT NOT NULL DEFAULT '',
			PRIMARY KEY (application_id, field_id)
		)`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	return nil
}

var defaultStatuses = []string{
	"Applied", "Phone Screen", "Interview", "Offer", "Rejected", "Withdrawn",
}

func (s *Store) seed() error {
	for _, name := range defaultStatuses {
		_, err := s.db.Exec(
			`INSERT OR IGNORE INTO statuses (name) VALUES (?)`, name,
		)
		if err != nil {
			return fmt.Errorf("seed status %q: %w", name, err)
		}
	}
	return nil
}
