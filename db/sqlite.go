package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	_ "modernc.org/sqlite"
)

type ExecutionRecord struct {
	ID             int64     `json:"id"`
	Timestamp      time.Time `json:"timestamp"`
	StartRange     int       `json:"start_range"`
	EndRange       int       `json:"end_range"`
	TimeElapsedMs  float64   `json:"time_elapsed_ms"`
	TimeElapsedStr string    `json:"time_elapsed_str"`
	Algorithm      string    `json:"algorithm"`
	PrimesCount    int       `json:"primes_count"`
	Primes         []int     `json:"primes"`
}

type DB struct {
	sqlDB *sql.DB
}

// InitSQLite initializes the SQLite database, applies performance pragmas, and creates schema.
func InitSQLite(dbPath string) (*DB, error) {
	if dbPath == "" {
		dbPath = "primes.db"
	}

	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite database: %w", err)
	}

	// Performance and concurrency pragmas for SQLite (WAL mode, busy timeout)
	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA synchronous = NORMAL;",
	}
	for _, pragma := range pragmas {
		if _, err := sqlDB.Exec(pragma); err != nil {
			slog.Warn("failed to set sqlite pragma", "pragma", pragma, "error", err)
		}
	}

	// Create execution log table with primes column
	query := `
	CREATE TABLE IF NOT EXISTS prime_executions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp DATETIME NOT NULL,
		start_range INTEGER NOT NULL,
		end_range INTEGER NOT NULL,
		time_elapsed_ms REAL NOT NULL,
		time_elapsed_str TEXT NOT NULL,
		algorithm TEXT NOT NULL,
		primes_count INTEGER NOT NULL,
		primes TEXT NOT NULL DEFAULT '[]'
	);
	CREATE INDEX IF NOT EXISTS idx_prime_executions_timestamp ON prime_executions(timestamp);
	`
	if _, err := sqlDB.Exec(query); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("failed to initialize sqlite schema: %w", err)
	}

	// For existing databases, ensure the primes column exists
	_, _ = sqlDB.Exec(`ALTER TABLE prime_executions ADD COLUMN primes TEXT DEFAULT '[]';`)

	return &DB{sqlDB: sqlDB}, nil
}

// RecordExecution inserts a prime generation execution record into SQLite.
func (d *DB) RecordExecution(record ExecutionRecord) error {
	if d == nil || d.sqlDB == nil {
		return nil
	}

	primesJSON, err := json.Marshal(record.Primes)
	if err != nil {
		primesJSON = []byte("[]")
	}

	query := `
	INSERT INTO prime_executions (
		timestamp, start_range, end_range, time_elapsed_ms, time_elapsed_str, algorithm, primes_count, primes
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?);
	`
	_, err = d.sqlDB.Exec(
		query,
		record.Timestamp.Format("2006-01-02 15:04:05.000"),
		record.StartRange,
		record.EndRange,
		record.TimeElapsedMs,
		record.TimeElapsedStr,
		record.Algorithm,
		record.PrimesCount,
		string(primesJSON),
	)
	return err
}

// GetRecentExecutions retrieves the latest execution records ordered by most recent first.
func (d *DB) GetRecentExecutions(limit int) ([]ExecutionRecord, error) {
	if d == nil || d.sqlDB == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 10
	}

	query := `
	SELECT id, timestamp, start_range, end_range, time_elapsed_ms, time_elapsed_str, algorithm, primes_count, COALESCE(primes, '[]')
	FROM prime_executions
	ORDER BY id DESC
	LIMIT ?;
	`
	rows, err := d.sqlDB.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []ExecutionRecord
	for rows.Next() {
		var r ExecutionRecord
		var rawTS any
		var primesStr string
		if err := rows.Scan(&r.ID, &rawTS, &r.StartRange, &r.EndRange, &r.TimeElapsedMs, &r.TimeElapsedStr, &r.Algorithm, &r.PrimesCount, &primesStr); err != nil {
			return nil, err
		}
		switch v := rawTS.(type) {
		case time.Time:
			r.Timestamp = v
		case string:
			for _, layout := range []string{
				"2006-01-02 15:04:05.000",
				"2006-01-02 15:04:05",
				time.RFC3339Nano,
				time.RFC3339,
				"2006-01-02T15:04:05",
			} {
				if t, err := time.Parse(layout, v); err == nil {
					r.Timestamp = t
					break
				}
			}
		}

		if primesStr != "" {
			_ = json.Unmarshal([]byte(primesStr), &r.Primes)
		}
		if r.Primes == nil {
			r.Primes = []int{}
		}

		records = append(records, r)
	}
	return records, rows.Err()
}

// Close closes the underlying SQLite database connection.
func (d *DB) Close() error {
	if d != nil && d.sqlDB != nil {
		return d.sqlDB.Close()
	}
	return nil
}
