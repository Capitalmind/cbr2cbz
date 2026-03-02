package extract

import (
	"fmt"

	"cbr2cbz/internal/config"
	"cbr2cbz/internal/types"
)

// Extract attempts to extract files from a RAR archive.
// It tries rardecode first, then falls back to unrar if:
// - rardecode produced zero files
// - the error is corruption-class (not encryption/skip)
// - unrar is available
func Extract(path string, cfg *config.Config) types.ExtractionResult {
	result := ExtractWithRardecode(path, cfg)

	// If rardecode got files (even partial), use them
	if len(result.Files) > 0 {
		return result
	}

	// If no files and error is a skip-class error, don't try unrar
	if result.Error != nil && isSkipError(result.Error) {
		return result
	}

	// If no files and no error (empty archive), return as-is
	if result.Error == nil {
		return result
	}

	// Corruption-class error with zero files → try unrar fallback
	if !ShouldFallbackToUnrar(result.Error) {
		return result
	}

	if !UnrarAvailable() {
		result.Error = fmt.Errorf("rardecode failed (%w) and unrar binary not found", result.Error)
		return result
	}

	unrarResult := ExtractWithUnrar(path, cfg)
	unrarResult.UsedFallback = true

	if len(unrarResult.Files) > 0 {
		// unrar recovered files — always mark as partial
		unrarResult.Partial = true
		return unrarResult
	}

	// Both failed
	if unrarResult.Error != nil {
		result.Error = fmt.Errorf("rardecode: %w; unrar: %v", result.Error, unrarResult.Error)
	}
	return result
}
