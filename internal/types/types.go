package types

import "fmt"

// Result represents the outcome of a single file conversion.
type Result int

const (
	OK      Result = iota // Successful conversion
	PARTIAL               // Converted with some files unrecoverable
	ERROR                 // Conversion failed entirely
	SKIPPED               // Skipped (already exists, encrypted, etc.)
	RENAMED               // Was actually a ZIP, renamed to .cbz
)

func (r Result) String() string {
	switch r {
	case OK:
		return "OK"
	case PARTIAL:
		return "PARTIAL"
	case ERROR:
		return "ERROR"
	case SKIPPED:
		return "SKIPPED"
	case RENAMED:
		return "RENAMED"
	default:
		return fmt.Sprintf("Result(%d)", int(r))
	}
}

// ArchiveType identifies the detected archive format from magic bytes.
type ArchiveType int

const (
	ArchiveUnknown ArchiveType = iota
	ArchiveRAR4
	ArchiveRAR5
	ArchiveZIP
)

func (a ArchiveType) String() string {
	switch a {
	case ArchiveRAR4:
		return "RAR4"
	case ArchiveRAR5:
		return "RAR5"
	case ArchiveZIP:
		return "ZIP"
	default:
		return "Unknown"
	}
}

// ExtractedFile holds a single file extracted from an archive, kept in memory.
type ExtractedFile struct {
	Name string // Filename as stored in the archive (pre-sanitization)
	Data []byte // File contents
}

// ExtractionResult is the output of an extraction attempt.
type ExtractionResult struct {
	Files       []ExtractedFile
	Partial     bool   // True if some files could not be extracted
	UsedFallback bool  // True if unrar fallback was used
	Error       error  // Non-nil if extraction failed entirely
	TotalInArchive int // Total file count reported by archive (0 if unknown)
}

// FileResult records the outcome of converting a single .cbr file.
type FileResult struct {
	Path    string // Original .cbr path
	Output  string // Output .cbz path (empty on error)
	Result  Result
	Message string // Human-readable detail (error message, etc.)
}

// BatchResult aggregates results for a batch of conversions.
type BatchResult struct {
	Results []FileResult
}

// CountByResult returns the number of results with the given status.
func (b *BatchResult) CountByResult(r Result) int {
	n := 0
	for _, fr := range b.Results {
		if fr.Result == r {
			n++
		}
	}
	return n
}

// Total returns the total number of files processed.
func (b *BatchResult) Total() int {
	return len(b.Results)
}

// HasErrors returns true if any file resulted in ERROR or PARTIAL.
func (b *BatchResult) HasErrors() bool {
	for _, fr := range b.Results {
		if fr.Result == ERROR || fr.Result == PARTIAL {
			return true
		}
	}
	return false
}
