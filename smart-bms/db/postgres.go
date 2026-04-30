package db

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq" // PostgreSQL driver
)

// DB wraps the sql.DB connection pool
type DB struct {
	conn *sql.DB
}

// New opens a connection to PostgreSQL and creates tables if they don't exist
func New(dsn string) (*DB, error) {
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("db open: %w", err)
	}

	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("db ping: %w", err)
	}

	log.Println("[DB] Connected to PostgreSQL")

	db := &DB{conn: conn}
	if err := db.createTables(); err != nil {
		return nil, err
	}

	return db, nil
}

// createTables runs schema setup — safe to call on every startup (IF NOT EXISTS)
func (db *DB) createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS sensor_readings (
			id          SERIAL PRIMARY KEY,
			zone        INT NOT NULL,
			temperature FLOAT NOT NULL,
			humidity    FLOAT NOT NULL,
			recorded_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS security_events (
			id         SERIAL PRIMARY KEY,
			event_type TEXT NOT NULL,
			zone       INT NOT NULL,
			occurred_at TIMESTAMPTZ DEFAULT NOW()
		)`,
	}

	for _, q := range queries {
		if _, err := db.conn.Exec(q); err != nil {
			return fmt.Errorf("createTables: %w", err)
		}
	}

	log.Println("[DB] Tables ready")
	return nil
}

// Close releases the connection pool
func (db *DB) Close() {
	db.conn.Close()
}
