package store

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

// Config holds database configuration
type Config struct {
	Path string
}

// NewDB opens a new SQLite database connection
func NewDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}
	return db, nil
}

// Migrate runs database migrations
func Migrate(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS scan_events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		specimen_id TEXT NOT NULL,
		event_type TEXT NOT NULL,
		timestamp DATETIME NOT NULL,
		operator TEXT,
		location TEXT
	);

	CREATE TABLE IF NOT EXISTS timeline_nodes (
		id TEXT PRIMARY KEY,
		specimen_id TEXT NOT NULL,
		node_type TEXT NOT NULL,
		timestamp DATETIME NOT NULL,
		parent_node_id TEXT,
		data_json TEXT
	);

	CREATE TABLE IF NOT EXISTS anomalies (
		id TEXT PRIMARY KEY,
		specimen_id TEXT NOT NULL,
		anomaly_type TEXT NOT NULL,
		node_id TEXT,
		description TEXT,
		detected_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS departments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		contact TEXT
	);

	CREATE TABLE IF NOT EXISTS alerts (
		id TEXT PRIMARY KEY,
		anomaly_id TEXT NOT NULL,
		severity TEXT NOT NULL,
		message TEXT,
		acknowledged INTEGER DEFAULT 0,
		acknowledged_by TEXT,
		acknowledged_at DATETIME
	);

	CREATE INDEX IF NOT EXISTS idx_alerts_anomaly ON alerts(anomaly_id);
	CREATE INDEX IF NOT EXISTS idx_alerts_acknowledged ON alerts(acknowledged);
	`

	return err
}
	CREATE INDEX IF NOT EXISTS idx_timeline_nodes_specimen ON timeline_nodes(specimen_id);
	CREATE INDEX IF NOT EXISTS idx_anomalies_specimen ON anomalies(specimen_id);
	CREATE INDEX IF NOT EXISTS idx_anomalies_type ON anomalies(anomaly_type);
	`
	_, err := db.Exec(schema)
	return err
}