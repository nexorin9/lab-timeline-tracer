package store

import (
	"database/sql"
	"embed"
	"fmt"
	"strings"
)

//go:embed schema.sql
var schemaSQL embed.FS

// Migrate runs all database migrations
func (s *Store) Migrate() error {
	schema, err := schemaSQL.ReadFile("internal/store/schema.sql")
	if err != nil {
		return fmt.Errorf("failed to read schema: %w", err)
	}

	// Split by semicolon and execute each statement
	statements := strings.Split(string(schema), ";")
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("failed to execute: %w\nStatement: %s", err, stmt)
		}
	}
	return nil
}

// InitDB initializes the database with schema
func InitDB(db *sql.DB) error {
	schema, err := schemaSQL.ReadFile("internal/store/schema.sql")
	if err != nil {
		return fmt.Errorf("failed to read schema: %w", err)
	}

	statements := strings.Split(string(schema), ";")
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("failed to execute migration: %w\nStatement: %s", err, stmt)
		}
	}
	return nil
}