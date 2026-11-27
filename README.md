# Prime Number Generator & REST Server

A concise, robust, and high-performance Prime Number Generator written in Go. The application offers three distinct prime generation algorithms with different performance characteristics, accessible via both an interactive/flag-based Command Line Interface (CLI) and an HTTP REST API server with SQLite execution logging.

---

## Architecture Overview

```
prime-generator/
├── cli/
│   ├── cli.go                # CLI struct and configurable I/O streams
│   └── prime_generate.go     # Interactive & flag-based CLI logic, history view
├── config/
│   └── config.go             # Environment-driven application configuration
├── db/
│   ├── sqlite.go             # SQLite database layer, schema migration, execution logging
│   └── sqlite_test.go        # Unit tests for database operations
├── handler/
│   ├── handler.go            # Handler struct and dependency injection
│   ├── prime_generate.go     # Prime generation algorithms & request validation
│   └── prime_generate_test.go# Unit tests and benchmarks for algorithms
├── objects/
│   └── objects.go            # Common error and response types
├── view/
│   ├── view.go               # HTTP View controller
│   ├── prime_generate.go     # HTTP handlers (POST/GET generator, GET history)
│   └── prime_generate_test.go# HTTP integration tests via httptest
├── router.go                 # Gin route registration (/v1 and root endpoints)
├── main.go                   # Unified entrypoint (auto-routes CLI vs Server)
├── .env                      # Environment variable definitions
└── primes.db                 # SQLite database file (auto-created)
```

---

## Part 1: Prime Number Generation Strategies

All algorithms are implemented from scratch in pure Go without external prime-number packages.

| Algorithm | Identifier | Time Complexity | Space Complexity | Description & Best Use Case |
| :--- | :--- | :--- | :--- | :--- |
| **Trial Division** | `trial_division` | $\mathcal{O}(N \sqrt{M})$ | $\mathcal{O}(1)$ | Uses $6k \pm 1$ test. Best when checking small ranges or very large sparse numbers without memory allocation. |
| **Sieve of Eratosthenes** | `sieve_of_eratosthenes` | $\mathcal{O}(M \log \log M)$ | $\mathcal{O}(M)$ | Classic boolean sieve up to $M$. Extremely fast for moderate ranges starting from 2 up to $10^7$. |
| **Segmented Sieve** | `segmented_sieve` | $\mathcal{O}(M \log \log M)$ | $\mathcal{O}(\sqrt{M} + \Delta)$ | Computes base primes up to $\sqrt{M}$, then marks composites in 100k cache-friendly chunks. **Recommended** for large ranges or high start numbers. |

*($N$ = count of numbers in range, $M$ = range upper bound, $\Delta$ = chunk size = 100,000).*

---

## Running the Application

### 1. Command-Line Interface (CLI)

#### Direct Flag Mode:
```bash
# Using segmented sieve
go run . -s 1 -e 50 -a segmented_sieve

# Using trial division
go run . -s 10 -e 100 -a trial_division

# Using standard sieve
go run . -s 20 -e 70 -a sieve_of_eratosthenes
```

#### Interactive Mode:
Run without flags to be guided step-by-step:
```bash
go run . cli
```

#### View Execution History from CLI:
```bash
go run . -history
```

---

### 2. HTTP REST Server

Start the server:
```bash
go run .
# Or explicitly:
go run . server
```
Server runs on port `8080` (or `SERVER_PORT` configured in `.env`).

#### Endpoints:

#### A. Generate Primes (POST)
```bash
curl -X POST http://localhost:8080/v1/prime/generate \
  -H "Content-Type: application/json" \
  -d '{
    "start": 1,
    "end": 50,
    "algorithm": "segmented_sieve"
  }'
```
**Response (200 OK):**
```json
{
  "primes": [2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47],
  "time_elapsed": "15.2µs"
}
```

#### B. Generate Primes (GET)
```bash
curl "http://localhost:8080/v1/prime/generate?start=1&end=20&algorithm=trial_division"
```

#### C. View Execution History (GET)
```bash
curl "http://localhost:8080/v1/prime/history?limit=10"
```

---

## Part 2: Database & Execution Recording

Every execution (via HTTP or CLI) is automatically recorded in a SQLite database (`primes.db` by default, or `:memory:` for in-memory mode):

### Database Schema (`prime_executions`):
- `id`: INTEGER PRIMARY KEY AUTOINCREMENT
- `timestamp`: DATETIME (Execution start timestamp)
- `start_range`: INTEGER (Lower bound)
- `end_range`: INTEGER (Upper bound)
- `time_elapsed_ms`: REAL (Elapsed execution time in milliseconds)
- `time_elapsed_str`: TEXT (Formatted elapsed string, e.g. `15.2µs`)
- `algorithm`: TEXT (Algorithm chosen)
- `primes_count`: INTEGER (Total primes returned)
- `primes`: TEXT (JSON array of returned primes, e.g. `"[2,3,5,7]"`)

### Long-Running Server & Resource Management
- **WAL Mode (`PRAGMA journal_mode = WAL`)**: Allows concurrent reads without blocking writes.
- **Busy Timeout (`PRAGMA busy_timeout = 5000`)**: Prevents `database locked` errors under concurrent traffic.
- **Graceful Shutdown**: Listens for `SIGINT` / `SIGTERM` signals and uses `httpServer.Shutdown(ctx)` with a 5-second grace period to drain in-flight requests before closing database connections.

---

## Testing & Benchmarks

Run all unit tests:
```bash
go test -v ./...
```

Run benchmarks to compare algorithm performance:
```bash
go test -bench=. ./handler
```
