package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

// Config holds database configuration
type Config struct {
	Driver string
	DSN    string
}

// NewSQLiteDB creates a new SQLite database connection
func NewSQLiteDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Run migrations
	if err := runMigrations(db); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Println("Database connection established and migrations completed")
	return db, nil
}

// runMigrations creates the necessary database tables
func runMigrations(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS tasks (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		description TEXT,
		due_time DATETIME NOT NULL,
		status TEXT NOT NULL CHECK(status IN ('pending', 'completed')),
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
	CREATE INDEX IF NOT EXISTS idx_tasks_due_time ON tasks(due_time);
	CREATE INDEX IF NOT EXISTS idx_tasks_created_at ON tasks(created_at);
	`

	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to execute schema: %w", err)
	}

	return nil
}

// SeedData inserts sample data into the database
func SeedData(db *sql.DB) error {
	// Check if data already exists
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&count)
	if err != nil {
		return err
	}

	if count > 0 {
		log.Println("Database already contains data, skipping seed")
		return nil
	}

	// Insert sample tasks
	sampleTasks := `
	INSERT INTO tasks (id, title, description, due_time, status, created_at, updated_at) VALUES
	('550e8400-e29b-41d4-a716-446655440001', 'Complete project documentation', 'Write comprehensive README and API docs', datetime('now', '+2 days'), 'pending', datetime('now'), datetime('now')),
	('550e8400-e29b-41d4-a716-446655440002', 'Review pull requests', 'Review and merge pending PRs', datetime('now', '+1 day'), 'pending', datetime('now'), datetime('now')),
	('550e8400-e29b-41d4-a716-446655440003', 'Setup CI/CD pipeline', 'Configure GitHub Actions for automated testing', datetime('now', '+3 days'), 'pending', datetime('now'), datetime('now'));
	`

	_, err = db.Exec(sampleTasks)
	if err != nil {
		return fmt.Errorf("failed to seed data: %w", err)
	}

	log.Println("Sample data seeded successfully")
	return nil
}

// Close closes the database connection
func Close(db *sql.DB) error {
	if db != nil {
		return db.Close()
	}
	return nil
}

