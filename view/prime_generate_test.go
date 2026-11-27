package view

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"prime-generator/db"
	"prime-generator/handler"

	"github.com/gin-gonic/gin"
)

func setupTestServer(t *testing.T) (*gin.Engine, *db.DB) {
	gin.SetMode(gin.TestMode)

	dbPath := filepath.Join(t.TempDir(), "test_view.db")
	database, err := db.InitSQLite(dbPath)
	if err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}

	h := handler.NewHandler(database)
	v := NewView(h)

	router := gin.New()
	router.POST("/v1/prime/generate", v.GeneratePrime)
	router.GET("/v1/prime/generate", v.GeneratePrime)
	router.GET("/v1/prime/history", v.GetHistory)

	return router, database
}

func TestView_GeneratePrime_POST(t *testing.T) {
	router, database := setupTestServer(t)
	defer database.Close()

	payload := map[string]any{
		"start":     1,
		"end":       10,
		"algorithm": "segmented_sieve",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/v1/prime/generate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var res handler.GeneratePrimeResponse
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	expected := []int{2, 3, 5, 7}
	if len(res.Primes) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, res.Primes)
	}
	for i, v := range expected {
		if res.Primes[i] != v {
			t.Errorf("at index %d: expected %d, got %d", i, v, res.Primes[i])
		}
	}
}

func TestView_GeneratePrime_GET(t *testing.T) {
	router, database := setupTestServer(t)
	defer database.Close()

	req := httptest.NewRequest(http.MethodGet, "/v1/prime/generate?start=1&end=10&algorithm=trial_division", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var res handler.GeneratePrimeResponse
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	expected := []int{2, 3, 5, 7}
	if len(res.Primes) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, res.Primes)
	}
}

func TestView_GetHistory(t *testing.T) {
	router, database := setupTestServer(t)
	defer database.Close()

	// 1. Generate primes to record an entry
	payload := map[string]any{
		"start":     10,
		"end":       20,
		"algorithm": "sieve_of_eratosthenes",
	}
	body, _ := json.Marshal(payload)
	postReq := httptest.NewRequest(http.MethodPost, "/v1/prime/generate", bytes.NewBuffer(body))
	postReq.Header.Set("Content-Type", "application/json")
	wPost := httptest.NewRecorder()
	router.ServeHTTP(wPost, postReq)

	if wPost.Code != http.StatusOK {
		t.Fatalf("failed to post: %s", wPost.Body.String())
	}

	// 2. Fetch history
	getReq := httptest.NewRequest(http.MethodGet, "/v1/prime/history?limit=10", nil)
	wGet := httptest.NewRecorder()
	router.ServeHTTP(wGet, getReq)

	if wGet.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d. Body: %s", wGet.Code, wGet.Body.String())
	}

	var history []db.ExecutionRecord
	if err := json.Unmarshal(wGet.Body.Bytes(), &history); err != nil {
		t.Fatalf("failed to parse history: %v", err)
	}

	if len(history) != 1 {
		t.Fatalf("expected 1 history record, got %d", len(history))
	}
	if history[0].Algorithm != "sieve_of_eratosthenes" {
		t.Errorf("expected algorithm sieve_of_eratosthenes, got %s", history[0].Algorithm)
	}
	if history[0].PrimesCount != 4 {
		t.Errorf("expected 4 primes, got %d", history[0].PrimesCount)
	}
}
