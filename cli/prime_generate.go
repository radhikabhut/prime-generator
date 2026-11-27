package cli

import (
	"bufio"
	"flag"
	"fmt"
	"strconv"
	"strings"

	"prime-generator/handler"
	"prime-generator/objects"
)

// GeneratePrime is a programmatic helper calling the handler's GeneratePrime method.
func (c *CLI) GeneratePrime(req handler.GeneratePrimeRequest) (*handler.GeneratePrimeResponse, error) {
	return c.handler.GeneratePrime(nil, req)
}

// Run parses CLI flags or starts interactive mode if no flags are provided.
func (c *CLI) Run(args []string) error {
	fs := flag.NewFlagSet("prime-generator-cli", flag.ContinueOnError)
	fs.SetOutput(c.out)

	start := fs.Int("start", 0, "Start of the range (positive integer)")
	end := fs.Int("end", 0, "End of the range (positive integer)")
	algorithm := fs.String("algorithm", "", "Algorithm to use: trial_division, sieve_of_eratosthenes, or segmented_sieve")
	history := fs.Bool("history", false, "View recent prime generation execution history from SQLite DB")

	fs.IntVar(start, "s", 0, "Shorthand for -start")
	fs.IntVar(end, "e", 0, "Shorthand for -end")
	fs.StringVar(algorithm, "a", "", "Shorthand for -algorithm")
	fs.BoolVar(history, "hist", false, "Shorthand for -history")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *history {
		return c.DisplayHistory(10)
	}

	// If no arguments or flags were passed, run in interactive mode
	if *start == 0 && *end == 0 && *algorithm == "" {
		return c.RunInteractive()
	}

	req := handler.GeneratePrimeRequest{
		Start:     *start,
		End:       *end,
		Algorithm: *algorithm,
	}

	return c.executeAndDisplay(req)
}

// RunInteractive prompts the user via terminal for input.
func (c *CLI) RunInteractive() error {
	scanner := bufio.NewScanner(c.in)

	fmt.Fprintln(c.out, "========================================")
	fmt.Fprintln(c.out, "       Prime Number Generator CLI       ")
	fmt.Fprintln(c.out, "========================================")
	fmt.Fprintln(c.out, "Options:")
	fmt.Fprintln(c.out, "  1) Generate Prime Numbers")
	fmt.Fprintln(c.out, "  2) View Execution History (SQLite DB)")
	fmt.Fprint(c.out, "Choose option [1-2, default: 1]: ")
	if scanner.Scan() {
		opt := strings.TrimSpace(scanner.Text())
		if opt == "2" {
			return c.DisplayHistory(10)
		}
	}

	// Prompt for start
	var start int
	for {
		fmt.Fprint(c.out, "\nEnter start number (> 0): ")
		if !scanner.Scan() {
			return scanner.Err()
		}
		input := strings.TrimSpace(scanner.Text())
		val, err := strconv.Atoi(input)
		if err != nil || val <= 0 {
			fmt.Fprintln(c.out, "Invalid input. Please enter a positive integer greater than 0.")
			continue
		}
		start = val
		break
	}

	// Prompt for end
	var end int
	for {
		fmt.Fprintf(c.out, "Enter end number (>= %d): ", start)
		if !scanner.Scan() {
			return scanner.Err()
		}
		input := strings.TrimSpace(scanner.Text())
		val, err := strconv.Atoi(input)
		if err != nil || val <= 0 {
			fmt.Fprintln(c.out, "Invalid input. Please enter a positive integer greater than 0.")
			continue
		}
		if val < start {
			fmt.Fprintf(c.out, "End number cannot be smaller than start number (%d).\n", start)
			continue
		}
		end = val
		break
	}

	// Prompt for algorithm
	fmt.Fprintln(c.out, "\nAvailable Algorithms:")
	fmt.Fprintln(c.out, "  1) Trial Division")
	fmt.Fprintln(c.out, "  2) Sieve of Eratosthenes")
	fmt.Fprintln(c.out, "  3) Segmented Sieve")
	var algo string
	for {
		fmt.Fprint(c.out, "Select algorithm [1-3]: ")
		if !scanner.Scan() {
			return scanner.Err()
		}
		input := strings.TrimSpace(scanner.Text())
		switch strings.ToLower(input) {
		case "1", "trial", "trial_division", "trial division", "trival division":
			algo = handler.AlgorithmTrialDivision
		case "2", "sieve", "sieve_of_eratosthenes", "sieve of eratosthenes", "eratosthenes":
			algo = handler.AlgorithmSieveOfEratosthenes
		case "3", "segmented", "segmented_sieve", "segmented sieve":
			algo = handler.AlgorithmSegmentedSieve
		default:
			fmt.Fprintln(c.out, "Invalid choice. Please enter 1, 2, or 3.")
			continue
		}
		break
	}

	req := handler.GeneratePrimeRequest{
		Start:     start,
		End:       end,
		Algorithm: algo,
	}

	return c.executeAndDisplay(req)
}

func (c *CLI) executeAndDisplay(req handler.GeneratePrimeRequest) error {
	res, err := c.handler.GeneratePrime(nil, req)
	if err != nil {
		if objErr, ok := err.(*objects.GenericError); ok {
			fmt.Fprintf(c.out, "\n[Error] %s (HTTP %d)\n", objErr.ErrMsg, objErr.StatusCode)
			return objErr
		}
		fmt.Fprintf(c.out, "\n[Error] %v\n", err)
		return err
	}

	fmt.Fprintf(c.out, "\n--- Results (Algorithm: %s) ---\n", req.Algorithm)
	fmt.Fprintf(c.out, "Range: [%d, %d]\n", req.Start, req.End)
	fmt.Fprintf(c.out, "Total Primes: %d\n", len(res.Primes))
	if res.TimeElapsed != "" {
		fmt.Fprintf(c.out, "Time Elapsed: %s\n", res.TimeElapsed)
	}
	if len(res.Primes) > 0 {
		fmt.Fprintf(c.out, "Primes: %v\n", res.Primes)
	} else {
		fmt.Fprintln(c.out, "Primes: []")
	}
	fmt.Fprintln(c.out, "Execution successfully recorded in SQLite DB.")
	fmt.Fprintln(c.out, "--------------------------------")

	return nil
}

// DisplayHistory prints the latest prime generation executions from SQLite.
func (c *CLI) DisplayHistory(limit int) error {
	if c.handler.GetDB() == nil {
		fmt.Fprintln(c.out, "SQLite database is not initialized.")
		return nil
	}

	records, err := c.handler.GetDB().GetRecentExecutions(limit)
	if err != nil {
		fmt.Fprintf(c.out, "Failed to retrieve history: %v\n", err)
		return err
	}

	if len(records) == 0 {
		fmt.Fprintln(c.out, "\nNo executions recorded in SQLite DB yet.")
		return nil
	}

	fmt.Fprintf(c.out, "\n=== Recent Prime Generation Executions (SQLite) ===\n")
	fmt.Fprintf(c.out, "%-4s | %-23s | %-12s | %-22s | %-10s | %-6s | %s\n", "ID", "Timestamp", "Range", "Algorithm", "Elapsed", "Count", "Primes")
	fmt.Fprintln(c.out, strings.Repeat("-", 125))
	for _, r := range records {
		rangeStr := fmt.Sprintf("[%d, %d]", r.StartRange, r.EndRange)
		primesPreview := fmt.Sprintf("%v", r.Primes)
		if len(primesPreview) > 35 {
			primesPreview = primesPreview[:32] + "..."
		}
		fmt.Fprintf(c.out, "%-4d | %-23s | %-12s | %-22s | %-10s | %-6d | %s\n",
			r.ID,
			r.Timestamp.Format("2006-01-02 15:04:05.000"),
			rangeStr,
			r.Algorithm,
			r.TimeElapsedStr,
			r.PrimesCount,
			primesPreview,
		)
	}
	fmt.Fprintln(c.out, strings.Repeat("-", 125))
	return nil
}
