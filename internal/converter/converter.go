package converter

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"cbr2cbz/internal/config"
	"cbr2cbz/internal/extract"
	"cbr2cbz/internal/magic"
	"cbr2cbz/internal/sanitize"
	"cbr2cbz/internal/syserr"
	"cbr2cbz/internal/types"
	"cbr2cbz/internal/zipwriter"
)

// ConvertFile runs the full conversion pipeline for a single .cbr file.
func ConvertFile(cbrPath string, cfg *config.Config) types.FileResult {
	// Replace .cbr extension (any case) with .cbz
	cbzPath := cbrPath[:len(cbrPath)-4] + ".cbz"

	// Skip if .cbz already exists
	if _, err := os.Stat(cbzPath); err == nil {
		return types.FileResult{
			Path:    cbrPath,
			Output:  cbzPath,
			Result:  types.SKIPPED,
			Message: "CBZ already exists",
		}
	}

	// Magic byte detection
	archiveType, err := magic.Detect(cbrPath)
	if err != nil {
		return types.FileResult{
			Path:    cbrPath,
			Result:  types.ERROR,
			Message: fmt.Sprintf("cannot read file: %v", syserr.Classify(err)),
		}
	}

	// ZIP-as-CBR: rename (or copy if --keep)
	if archiveType == types.ArchiveZIP {
		if cfg.Keep {
			if err := copyFile(cbrPath, cbzPath); err != nil {
				return types.FileResult{
					Path:    cbrPath,
					Result:  types.ERROR,
					Message: fmt.Sprintf("copy failed: %v", syserr.Classify(err)),
				}
			}
		} else {
			if err := os.Rename(cbrPath, cbzPath); err != nil {
				return types.FileResult{
					Path:    cbrPath,
					Result:  types.ERROR,
					Message: fmt.Sprintf("rename failed: %v", syserr.Classify(err)),
				}
			}
		}
		return types.FileResult{
			Path:   cbrPath,
			Output: cbzPath,
			Result: types.RENAMED,
		}
	}

	// Unknown format: skip
	if archiveType == types.ArchiveUnknown {
		return types.FileResult{
			Path:    cbrPath,
			Result:  types.ERROR,
			Message: "not a recognized archive format",
		}
	}

	// RAR extraction
	exResult := extract.Extract(cbrPath, cfg)

	if exResult.Error != nil && len(exResult.Files) == 0 {
		msg := fmt.Sprintf("extraction failed: %v", exResult.Error)
		if reason := extract.SkipReason(exResult.Error); reason != "" {
			msg = reason
			return types.FileResult{
				Path:    cbrPath,
				Result:  types.SKIPPED,
				Message: msg,
			}
		}
		return types.FileResult{
			Path:    cbrPath,
			Result:  types.ERROR,
			Message: msg,
		}
	}

	if len(exResult.Files) == 0 {
		return types.FileResult{
			Path:    cbrPath,
			Result:  types.ERROR,
			Message: "archive contains no files",
		}
	}

	// Sanitize filenames
	cleaned := sanitize.SanitizeFiles(exResult.Files)
	if len(cleaned) == 0 {
		return types.FileResult{
			Path:    cbrPath,
			Result:  types.ERROR,
			Message: "no files remaining after sanitization",
		}
	}

	// Write CBZ
	if err := zipwriter.WriteCBZ(cleaned, cbzPath); err != nil {
		return types.FileResult{
			Path:    cbrPath,
			Result:  types.ERROR,
			Message: fmt.Sprintf("write CBZ failed: %v", syserr.Classify(err)),
		}
	}

	// Delete original (unless --keep or partial extraction)
	if !cfg.Keep && !exResult.Partial {
		if err := os.Remove(cbrPath); err != nil {
			return types.FileResult{
				Path:    cbrPath,
				Output:  cbzPath,
				Result:  types.OK,
				Message: fmt.Sprintf("converted but could not delete original: %v", syserr.Classify(err)),
			}
		}
	}

	if exResult.Partial {
		return types.FileResult{
			Path:    cbrPath,
			Output:  cbzPath,
			Result:  types.PARTIAL,
			Message: fmt.Sprintf("%d files extracted", len(cleaned)),
		}
	}

	return types.FileResult{
		Path:   cbrPath,
		Output: cbzPath,
		Result: types.OK,
	}
}

// copyFile copies src to dst using a temp file + rename for NAS safety.
func copyFile(src, dst string) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp, err := os.CreateTemp(filepath.Dir(dst), ".cbr2cbz-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()

	success := false
	defer func() {
		if !success {
			tmp.Close()
			os.Remove(tmpPath)
		}
	}()

	if _, err := io.Copy(tmp, in); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		return err
	}

	success = true
	return nil
}
