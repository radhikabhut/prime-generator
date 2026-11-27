package db

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestSQLite_RecordAndRetrieveExecution(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test_primes.db")
	database, err := InitSQLite(dbPath)
	if err != nil {
		t.Fatalf("failed to init sqlite db: %v", err)
	}
	defer database.Close()

	now := time.Now().Truncate(time.Millisecond)
	record := ExecutionRecord{
		Timestamp:      now,
		StartRange:     1,
		EndRange:       50,
		TimeElapsedMs:  12.34,
		TimeElapsedStr: "12.34ms",
		Algorithm:      "segmented_sieve",
		PrimesCount:    15,
		Primes:         []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47},
	}

	if err := database.RecordExecution(record); err != nil {
		t.Fatalf("failed to record execution: %v", err)
	}

	records, err := database.GetRecentExecutions(5)
	if err != nil {
		t.Fatalf("failed to get recent executions: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}

	retrieved := records[0]
	if retrieved.StartRange != record.StartRange {
		t.Errorf("expected StartRange %d, got %d", record.StartRange, retrieved.StartRange)
	}
	if retrieved.EndRange != record.EndRange {
		t.Errorf("expected EndRange %d, got %d", record.EndRange, retrieved.EndRange)
	}
	if retrieved.Algorithm != record.Algorithm {
		t.Errorf("expected Algorithm %s, got %s", record.Algorithm, retrieved.Algorithm)
	}
	if retrieved.PrimesCount != record.PrimesCount {
		t.Errorf("expected PrimesCount %d, got %d", record.PrimesCount, retrieved.PrimesCount)
	}
	if !reflect.DeepEqual(retrieved.Primes, record.Primes) {
		t.Errorf("expected Primes %v, got %v", record.Primes, retrieved.Primes)
	}
}
