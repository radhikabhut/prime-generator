package handler

import (
	"reflect"
	"testing"

	"prime-generator/db"
	"prime-generator/objects"
)

func TestPrimeAlgorithmsEquivalence(t *testing.T) {
	testRanges := []struct {
		name     string
		start    int
		end      int
		expected []int
	}{
		{
			name:     "range 1 to 10",
			start:    1,
			end:      10,
			expected: []int{2, 3, 5, 7},
		},
		{
			name:     "range 2 to 30",
			start:    2,
			end:      30,
			expected: []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29},
		},
		{
			name:     "range with no primes",
			start:    14,
			end:      16,
			expected: []int{},
		},
		{
			name:     "single prime number",
			start:    17,
			end:      17,
			expected: []int{17},
		},
		{
			name:     "single composite number",
			start:    25,
			end:      25,
			expected: []int{},
		},
		{
			name:     "range 50 to 100",
			start:    50,
			end:      100,
			expected: []int{53, 59, 61, 67, 71, 73, 79, 83, 89, 97},
		},
		{
			name:     "start greater than end",
			start:    10,
			end:      5,
			expected: []int{},
		},
	}

	for _, tc := range testRanges {
		t.Run(tc.name, func(t *testing.T) {
			resTrial := GeneratePrimesTrialDivision(tc.start, tc.end)
			resSieve := GeneratePrimesSieveOfEratosthenes(tc.start, tc.end)
			resSegmented := GeneratePrimesSegmentedSieve(tc.start, tc.end)

			if !reflect.DeepEqual(resTrial, tc.expected) {
				t.Errorf("TrialDivision failed: expected %v, got %v", tc.expected, resTrial)
			}
			if !reflect.DeepEqual(resSieve, tc.expected) {
				t.Errorf("SieveOfEratosthenes failed: expected %v, got %v", tc.expected, resSieve)
			}
			if !reflect.DeepEqual(resSegmented, tc.expected) {
				t.Errorf("SegmentedSieve failed: expected %v, got %v", tc.expected, resSegmented)
			}
		})
	}
}

func TestGeneratePrime_ValidationErrors(t *testing.T) {
	tempDB, err := db.InitSQLite(t.TempDir() + "/test_validation.db")
	if err != nil {
		t.Fatalf("failed to init temp sqlite: %v", err)
	}
	defer tempDB.Close()

	h := NewHandler(tempDB)

	tests := []struct {
		name        string
		req         GeneratePrimeRequest
		expectedErr string
	}{
		{
			name:        "start is zero",
			req:         GeneratePrimeRequest{Start: 0, End: 10, Algorithm: "trial_division"},
			expectedErr: "0 is not allowed.",
		},
		{
			name:        "start is negative",
			req:         GeneratePrimeRequest{Start: -5, End: 10, Algorithm: "trial_division"},
			expectedErr: "negative numbers are not allowed, Add positive number ",
		},
		{
			name:        "end is zero",
			req:         GeneratePrimeRequest{Start: 5, End: 0, Algorithm: "trial_division"},
			expectedErr: "0 is not allowed.",
		},
		{
			name:        "end is negative",
			req:         GeneratePrimeRequest{Start: 5, End: -2, Algorithm: "trial_division"},
			expectedErr: "negative numbers are not allowed, Add positive number ",
		},
		{
			name:        "start greater than end",
			req:         GeneratePrimeRequest{Start: 50, End: 20, Algorithm: "trial_division"},
			expectedErr: "start cannot be greater than end",
		},
		{
			name:        "missing algorithm",
			req:         GeneratePrimeRequest{Start: 1, End: 20, Algorithm: ""},
			expectedErr: "algorithm is required. Supported options: 'trial_division', 'sieve_of_eratosthenes', 'segmented_sieve'",
		},
		{
			name:        "invalid algorithm",
			req:         GeneratePrimeRequest{Start: 1, End: 20, Algorithm: "random_algo"},
			expectedErr: "invalid algorithm. Supported options: 'trial_division', 'sieve_of_eratosthenes', 'segmented_sieve'",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := h.GeneratePrime(nil, tc.req)
			if resp != nil {
				t.Errorf("expected nil response on error, got %v", resp)
			}
			if err == nil {
				t.Fatalf("expected error, got nil")
			}
			objErr, ok := err.(*objects.GenericError)
			if !ok {
				t.Fatalf("expected *objects.GenericError, got %T", err)
			}
			if objErr.ErrMsg != tc.expectedErr {
				t.Errorf("expected errMsg %q, got %q", tc.expectedErr, objErr.ErrMsg)
			}
		})
	}
}

func TestGeneratePrime_SuccessAlgorithms(t *testing.T) {
	tempDB, err := db.InitSQLite(t.TempDir() + "/test_handler.db")
	if err != nil {
		t.Fatalf("failed to init temp sqlite: %v", err)
	}
	defer tempDB.Close()

	h := NewHandler(tempDB)

	algorithms := []string{
		"trial_division",
		"trival division",
		"sieve_of_eratosthenes",
		"sieve",
		"segmented_sieve",
		"segmented",
	}

	expectedPrimes := []int{11, 13, 17, 19}

	for _, algo := range algorithms {
		t.Run("algorithm_"+algo, func(t *testing.T) {
			req := GeneratePrimeRequest{
				Start:     10,
				End:       20,
				Algorithm: algo,
			}
			res, err := h.GeneratePrime(nil, req)
			if err != nil {
				t.Fatalf("unexpected error for %s: %v", algo, err)
			}
			if !reflect.DeepEqual(res.Primes, expectedPrimes) {
				t.Errorf("expected %v, got %v", expectedPrimes, res.Primes)
			}
			if res.TimeElapsed == "" {
				t.Errorf("expected non-empty TimeElapsed")
			}
		})
	}

	// Verify that records were written to SQLite
	records, err := tempDB.GetRecentExecutions(len(algorithms))
	if err != nil {
		t.Fatalf("failed to retrieve records: %v", err)
	}
	if len(records) != len(algorithms) {
		t.Errorf("expected %d records in SQLite, got %d", len(algorithms), len(records))
	}
}

func BenchmarkPrimeAlgorithms(b *testing.B) {
	start := 1
	end := 50000

	b.Run("TrialDivision", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = GeneratePrimesTrialDivision(start, end)
		}
	})

	b.Run("SieveOfEratosthenes", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = GeneratePrimesSieveOfEratosthenes(start, end)
		}
	})

	b.Run("SegmentedSieve", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = GeneratePrimesSegmentedSieve(start, end)
		}
	})
}
