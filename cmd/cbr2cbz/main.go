package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	flag "github.com/spf13/pflag"

	"cbr2cbz/internal/config"
	"cbr2cbz/internal/logging"
	"cbr2cbz/internal/types"
	"cbr2cbz/internal/worker"
)

var version = "dev"

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[0;31m"
	colorGreen  = "\033[0;32m"
	colorYellow = "\033[1;33m"
	colorCyan   = "\033[0;36m"
)

func main() {
	os.Exit(run())
}

func run() int {
	cfg := config.DefaultConfig()

	flag.IntVarP(&cfg.Workers, "workers", "j", cfg.Workers, "number of parallel workers")
	flag.BoolVar(&cfg.DryRun, "dry-run", false, "show what would be converted without doing it")
	flag.BoolVar(&cfg.Keep, "keep", false, "keep ALL original .cbr files after conversion")
	flag.BoolVar(&cfg.SmallestFirst, "smallest-first", false, "process smallest files first")
	flag.StringVar(&cfg.LogFile, "log", cfg.LogFile, "failure log path")
	flag.BoolVarP(&cfg.Verbose, "verbose", "v", false, "verbose output")
	showVersion := flag.Bool("version", false, "print version and exit")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, `cbr2cbz - convert CBR (RAR) comic book archives to CBZ (ZIP) format

USAGE
    cbr2cbz [flags] <path>...

    Each <path> can be a directory (recursively scanned for .cbr files)
    or a single .cbr file.

EXAMPLES
    Convert all .cbr files in a directory tree:
        cbr2cbz /mnt/nas/comics/

    Preview what would be converted:
        cbr2cbz --dry-run /mnt/nas/comics/

    Keep original .cbr files (even clean conversions):
        cbr2cbz --keep /mnt/nas/comics/

    Process smallest files first with 4 workers:
        cbr2cbz --smallest-first -j 4 /mnt/nas/comics/

    Convert specific files with verbose output:
        cbr2cbz -v manga_vol1.cbr manga_vol2.cbr

    Custom failure log path:
        cbr2cbz --log /tmp/failures.log /mnt/nas/comics/

FLAGS
    -j, --workers N          Number of parallel workers (default: NumCPU)
        --dry-run            Show what would be converted without doing it
        --keep               Keep ALL original .cbr files after conversion
        --smallest-first     Process smallest files first
        --log FILE           Failure log path (default: cbr2cbz_failures.log)
    -v, --verbose            Verbose output
        --version            Print version and exit

BEHAVIOR
    By default, original .cbr files are deleted after a clean conversion.
    Files with issues (PARTIAL or ERROR) are always kept.
    Use --keep to preserve all originals regardless of result.

EXIT CODES
    0    All files converted successfully
    1    One or more files had errors or partial results
    2    Invalid arguments or usage error
`)
	}

	flag.Parse()

	if *showVersion {
		fmt.Printf("cbr2cbz %s\n", version)
		return 0
	}

	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: no input paths specified\n\n")
		flag.Usage()
		return 2
	}

	cfg.Paths = args

	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		return 2
	}

	if cfg.Verbose {
		fmt.Printf("cbr2cbz %s\n", version)
		fmt.Printf("Workers: %d\n", cfg.Workers)
		fmt.Printf("Paths: %s\n", strings.Join(cfg.Paths, ", "))
		if cfg.DryRun {
			fmt.Println("Mode: dry-run")
		}
		if cfg.Keep {
			fmt.Println("Keep originals: yes")
		}
		fmt.Println("-------------------------------------------")
	}

	// Collect files
	files, err := worker.CollectCBRFiles(cfg.Paths)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error collecting files: %s\n", err)
		return 1
	}

	if len(files) == 0 {
		fmt.Println("No .cbr files found.")
		return 0
	}

	if cfg.SmallestFirst {
		worker.SortBySize(files)
	}

	fmt.Printf("Found %d .cbr file(s)\n", len(files))

	// Dry-run mode
	if cfg.DryRun {
		for _, f := range files {
			fmt.Printf("  %s\n", f)
		}
		return 0
	}

	// Process
	var mu sync.Mutex
	batch := worker.ProcessBatch(files, &cfg, func(idx, total int, result types.FileResult) {
		mu.Lock()
		defer mu.Unlock()
		printResult(idx+1, total, result, cfg.Verbose)
	})

	// Summary
	fmt.Println("-------------------------------------------")
	printSummary(&batch)

	// Write failure log
	if batch.HasErrors() {
		if err := logging.WriteFailureLog(cfg.LogFile, &batch); err != nil {
			fmt.Fprintf(os.Stderr, "%sWarning: could not write failure log: %s%s\n", colorYellow, err, colorReset)
		} else {
			fmt.Printf("%sFailures logged to: %s%s\n", colorRed, cfg.LogFile, colorReset)
		}
		return 1
	}

	return 0
}

func printResult(num, total int, r types.FileResult, verbose bool) {
	name := filepath.Base(r.Path)
	if r.Output != "" {
		name = filepath.Base(r.Output)
	}

	prefix := fmt.Sprintf("[%d/%d]", num, total)

	switch r.Result {
	case types.OK:
		fmt.Printf("%s %sOK%s      %s\n", prefix, colorGreen, colorReset, name)
	case types.PARTIAL:
		fmt.Printf("%s %sPARTIAL%s %s\n", prefix, colorYellow, colorReset, name)
		if verbose && r.Message != "" {
			fmt.Printf("         %s\n", r.Message)
		}
	case types.ERROR:
		fmt.Printf("%s %sERROR%s   %s\n", prefix, colorRed, colorReset, name)
		if verbose && r.Message != "" {
			fmt.Printf("         %s\n", r.Message)
		}
	case types.SKIPPED:
		fmt.Printf("%s %sSKIP%s    %s\n", prefix, colorCyan, colorReset, name)
		if verbose && r.Message != "" {
			fmt.Printf("         %s\n", r.Message)
		}
	case types.RENAMED:
		fmt.Printf("%s %sRENAMED%s %s\n", prefix, colorGreen, colorReset, name)
	}
}

func printSummary(batch *types.BatchResult) {
	ok := batch.CountByResult(types.OK)
	partial := batch.CountByResult(types.PARTIAL)
	errors := batch.CountByResult(types.ERROR)
	skipped := batch.CountByResult(types.SKIPPED)
	renamed := batch.CountByResult(types.RENAMED)

	parts := []string{}
	if ok > 0 {
		parts = append(parts, fmt.Sprintf("%sConverted: %d%s", colorGreen, ok, colorReset))
	}
	if renamed > 0 {
		parts = append(parts, fmt.Sprintf("%sRenamed: %d%s", colorGreen, renamed, colorReset))
	}
	if partial > 0 {
		parts = append(parts, fmt.Sprintf("%sPartial: %d%s", colorYellow, partial, colorReset))
	}
	if skipped > 0 {
		parts = append(parts, fmt.Sprintf("Skipped: %d", skipped))
	}
	if errors > 0 {
		parts = append(parts, fmt.Sprintf("%sErrors: %d%s", colorRed, errors, colorReset))
	}

	fmt.Println(strings.Join(parts, " | "))
}
