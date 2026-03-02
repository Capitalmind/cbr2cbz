package logging

import (
	"fmt"
	"os"
	"time"

	"cbr2cbz/internal/types"
)

// WriteFailureLog writes a structured failure log for PARTIAL and ERROR results.
// Uses named return for Close() error handling (critical for NAS mounts).
func WriteFailureLog(path string, batch *types.BatchResult) (err error) {
	// Only write if there are failures
	hasFailures := false
	for _, r := range batch.Results {
		if r.Result == types.ERROR || r.Result == types.PARTIAL {
			hasFailures = true
			break
		}
	}
	if !hasFailures {
		return nil
	}

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create failure log: %w", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close failure log: %w", cerr)
		}
	}()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Fprintf(f, "cbr2cbz failure log — %s\n", timestamp)
	fmt.Fprintf(f, "========================================\n\n")

	for _, r := range batch.Results {
		switch r.Result {
		case types.ERROR:
			fmt.Fprintf(f, "[ERROR]   %s\n", r.Path)
			if r.Message != "" {
				fmt.Fprintf(f, "  Reason: %s\n", r.Message)
			}
			fmt.Fprintln(f)
		case types.PARTIAL:
			fmt.Fprintf(f, "[PARTIAL] %s\n", r.Path)
			if r.Message != "" {
				fmt.Fprintf(f, "  Detail: %s\n", r.Message)
			}
			if r.Output != "" {
				fmt.Fprintf(f, "  Output: %s\n", r.Output)
			}
			fmt.Fprintln(f)
		}
	}

	return nil
}
