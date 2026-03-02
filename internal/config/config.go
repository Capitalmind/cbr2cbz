package config

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

// Config holds all runtime configuration for cbr2cbz.
type Config struct {
	Paths      []string // Resolved file/directory paths from CLI args
	Workers    int      // Number of parallel workers
	DryRun     bool     // Show what would be converted without doing it
	Keep       bool     // Keep original .cbr after conversion
	LogFile    string   // Failure log path
	Verbose       bool // Verbose output
	SmallestFirst bool // Process smallest files first

	// Safety limits
	MaxDictionarySize int64  // rardecode MaxDictionarySize (bytes)
	MaxArchiveSize    int64  // Per-archive output cap (bytes)
	MaxFileSize       int64  // Per-file output cap (bytes)
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		Workers:           runtime.NumCPU(),
		LogFile:           "cbr2cbz_failures.log",
		MaxDictionarySize: 1 << 30,         // 1 GB
		MaxArchiveSize:    10 * (1 << 30),   // 10 GB
		MaxFileSize:       500 * (1 << 20),  // 500 MB
	}
}

// Validate checks the config and returns an error if it's invalid.
func (c *Config) Validate() error {
	if len(c.Paths) == 0 {
		return fmt.Errorf("no input paths specified")
	}
	if c.Workers < 1 {
		return fmt.Errorf("worker count must be at least 1, got %d", c.Workers)
	}
	for _, p := range c.Paths {
		info, err := os.Stat(p)
		if err != nil {
			return fmt.Errorf("cannot access %q: %w", p, err)
		}
		if !info.IsDir() && !isCBRFile(p) {
			return fmt.Errorf("%q is not a directory or .cbr file", p)
		}
	}
	return nil
}

func isCBRFile(path string) bool {
	return strings.HasSuffix(strings.ToLower(path), ".cbr")
}
