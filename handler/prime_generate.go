package handler

import (
	"log/slog"
	"math"
	"net/http"
	"strings"
	"time"

	"prime-generator/db"
	"prime-generator/objects"

	"github.com/gin-gonic/gin"
)

const (
	AlgorithmTrialDivision       = "trial_division"
	AlgorithmSieveOfEratosthenes = "sieve_of_eratosthenes"
	AlgorithmSegmentedSieve      = "segmented_sieve"
)

type GeneratePrimeRequest struct {
	Start     int    `json:"start" form:"start"`
	End       int    `json:"end" form:"end"`
	Algorithm string `json:"algorithm" form:"algorithm"`
}

type GeneratePrimeResponse struct {
	Primes      []int  `json:"primes"`
	TimeElapsed string `json:"time_elapsed,omitempty"`
}

func (h *Handler) GeneratePrime(ctx *gin.Context, req GeneratePrimeRequest) (*GeneratePrimeResponse, error) {
	startTime := time.Now()

	if req.Start == 0 {
		slog.Error("0 is not allowed")
		return nil, &objects.GenericError{
			Status:     false,
			ErrMsg:     "0 is not allowed.",
			StatusCode: http.StatusBadRequest,
		}
	}

	if (req.Start) < 0 {
		slog.Error("negative numbers are not allowed")
		return nil, &objects.GenericError{
			Status:     false,
			ErrMsg:     "negative numbers are not allowed, Add positive number ",
			StatusCode: http.StatusBadRequest,
		}
	}

	if req.End == 0 {
		slog.Error("0 is not allowed")
		return nil, &objects.GenericError{
			Status:     false,
			ErrMsg:     "0 is not allowed.",
			StatusCode: http.StatusBadRequest,
		}
	}

	if (req.End) < 0 {
		slog.Error("negative numbers are not allowed")
		return nil, &objects.GenericError{
			Status:     false,
			ErrMsg:     "negative numbers are not allowed, Add positive number ",
			StatusCode: http.StatusBadRequest,
		}
	}

	if req.Start > req.End {
		slog.Error("start cannot be greater than end")
		return nil, &objects.GenericError{
			Status:     false,
			ErrMsg:     "start cannot be greater than end",
			StatusCode: http.StatusBadRequest,
		}
	}

	normalizedAlgo := strings.ToLower(strings.TrimSpace(req.Algorithm))
	normalizedAlgo = strings.ReplaceAll(normalizedAlgo, "-", "_")
	normalizedAlgo = strings.ReplaceAll(normalizedAlgo, " ", "_")

	var primes []int
	switch normalizedAlgo {
	case "trial_division", "trival_division", "trial", "1":
		primes = GeneratePrimesTrialDivision(req.Start, req.End)

	case "sieve_of_eratosthenes", "sieve_of_erathosthenes", "eratosthenes", "erathosthenes", "sieve", "2":
		if req.End > 100000000 {
			slog.Error("end value too large for standard sieve", "end", req.End)
			return nil, &objects.GenericError{
				Status:     false,
				ErrMsg:     "end value is too large for standard sieve (max 100,000,000); please use segmented_sieve instead",
				StatusCode: http.StatusBadRequest,
			}
		}
		primes = GeneratePrimesSieveOfEratosthenes(req.Start, req.End)

	case "segmented_sieve", "segmented", "3":
		primes = GeneratePrimesSegmentedSieve(req.Start, req.End)

	case "":
		slog.Error("algorithm is required")
		return nil, &objects.GenericError{
			Status:     false,
			ErrMsg:     "algorithm is required. Supported options: 'trial_division', 'sieve_of_eratosthenes', 'segmented_sieve'",
			StatusCode: http.StatusBadRequest,
		}

	default:
		slog.Error("invalid algorithm specified", "algorithm", req.Algorithm)
		return nil, &objects.GenericError{
			Status:     false,
			ErrMsg:     "invalid algorithm. Supported options: 'trial_division', 'sieve_of_eratosthenes', 'segmented_sieve'",
			StatusCode: http.StatusBadRequest,
		}
	}

	elapsed := time.Since(startTime)

	// Record execution in SQLite DB
	if h.db != nil {
		record := db.ExecutionRecord{
			Timestamp:      startTime,
			StartRange:     req.Start,
			EndRange:       req.End,
			TimeElapsedMs:  float64(elapsed.Microseconds()) / 1000.0,
			TimeElapsedStr: elapsed.String(),
			Algorithm:      normalizedAlgo,
			PrimesCount:    len(primes),
			Primes:         primes,
		}
		if err := h.db.RecordExecution(record); err != nil {
			slog.Error("failed to record execution in sqlite", "error", err)
		}
	}

	return &GeneratePrimeResponse{
		Primes:      primes,
		TimeElapsed: elapsed.String(),
	}, nil
}

// GeneratePrimesTrialDivision generates primes in [start, end] using trial division (6k +/- 1 optimization).
func GeneratePrimesTrialDivision(start, end int) []int {
	primes := make([]int, 0)
	if start > end || end < 2 {
		return primes
	}
	if start < 2 {
		start = 2
	}

	for n := start; n <= end; n++ {
		if isPrime(n) {
			primes = append(primes, n)
		}
	}
	return primes
}

// isPrime checks if a number is prime using the 6k +/- 1 trial division method.
func isPrime(n int) bool {
	if n <= 1 {
		return false
	}
	if n <= 3 {
		return true
	}
	if n%2 == 0 || n%3 == 0 {
		return false
	}
	for i := 5; i*i <= n; i += 6 {
		if n%i == 0 || n%(i+2) == 0 {
			return false
		}
	}
	return true
}

// GeneratePrimesSieveOfEratosthenes generates primes in [start, end] using the standard Sieve of Eratosthenes.
func GeneratePrimesSieveOfEratosthenes(start, end int) []int {
	primes := make([]int, 0)
	if start > end || end < 2 {
		return primes
	}
	if start < 2 {
		start = 2
	}

	composite := make([]bool, end+1)
	for p := 2; p*p <= end; p++ {
		if !composite[p] {
			for i := p * p; i <= end; i += p {
				composite[i] = true
			}
		}
	}

	for i := start; i <= end; i++ {
		if !composite[i] {
			primes = append(primes, i)
		}
	}
	return primes
}

// GeneratePrimesSegmentedSieve generates primes in [start, end] using the segmented sieve algorithm.
func GeneratePrimesSegmentedSieve(start, end int) []int {
	primes := make([]int, 0)
	if start > end || end < 2 {
		return primes
	}
	if start < 2 {
		start = 2
	}

	// Find base primes up to sqrt(end) using simple sieve
	limit := int(math.Sqrt(float64(end)))
	basePrimes := simpleSieve(limit)

	// Segment size of 100,000 keeps memory overhead minimal and cache-friendly
	chunkSize := 100000
	for low := start; low <= end; low += chunkSize {
		high := low + chunkSize - 1
		if high > end {
			high = end
		}

		segmentSize := high - low + 1
		isComposite := make([]bool, segmentSize)

		for _, p := range basePrimes {
			// Find minimum multiple of p that is >= low
			startIdx := (low + p - 1) / p * p
			if startIdx < p*p {
				startIdx = p * p
			}

			for j := startIdx; j <= high; j += p {
				isComposite[j-low] = true
			}
		}

		for n := low; n <= high; n++ {
			if n >= 2 && !isComposite[n-low] {
				primes = append(primes, n)
			}
		}
	}

	return primes
}

// simpleSieve finds all primes up to limit using standard sieve.
func simpleSieve(limit int) []int {
	if limit < 2 {
		return nil
	}
	composite := make([]bool, limit+1)
	for p := 2; p*p <= limit; p++ {
		if !composite[p] {
			for i := p * p; i <= limit; i += p {
				composite[i] = true
			}
		}
	}
	primes := make([]int, 0)
	for p := 2; p <= limit; p++ {
		if !composite[p] {
			primes = append(primes, p)
		}
	}
	return primes
}
