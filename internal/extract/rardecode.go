package extract

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"

	"cbr2cbz/internal/config"
	"cbr2cbz/internal/types"

	"github.com/nwaples/rardecode/v2"
)

// skipErrors are non-corruption errors where unrar fallback won't help.
var skipErrors = []error{
	rardecode.ErrArchiveEncrypted,
	rardecode.ErrArchivedFileEncrypted,
	rardecode.ErrBadPassword,
	rardecode.ErrDictionaryTooLarge,
	rardecode.ErrUnknownVersion,
	rardecode.ErrNoArchiveBlock,
	rardecode.ErrNoSig,
	rardecode.ErrPlatformIntSize,
}

// isSkipError returns true if the error is one where unrar fallback won't help.
func isSkipError(err error) bool {
	for _, se := range skipErrors {
		if errors.Is(err, se) {
			return true
		}
	}
	return false
}

// ShouldFallbackToUnrar returns true if the error is corruption-class
// and unrar might be able to recover files.
func ShouldFallbackToUnrar(err error) bool {
	if err == nil {
		return false
	}
	// If it's a known skip error, don't fallback
	if isSkipError(err) {
		return false
	}
	// All other errors (corruption, truncation, unknown) → try unrar
	return true
}

// SkipReason returns a human-readable reason if the error means
// the file should be skipped entirely (no fallback).
func SkipReason(err error) string {
	switch {
	case errors.Is(err, rardecode.ErrArchiveEncrypted),
		errors.Is(err, rardecode.ErrArchivedFileEncrypted):
		return "archive is encrypted"
	case errors.Is(err, rardecode.ErrBadPassword):
		return "incorrect password"
	case errors.Is(err, rardecode.ErrDictionaryTooLarge):
		return "dictionary too large (safety limit)"
	case errors.Is(err, rardecode.ErrUnknownVersion):
		return "unsupported RAR version"
	case errors.Is(err, rardecode.ErrNoArchiveBlock),
		errors.Is(err, rardecode.ErrNoSig):
		return "not a valid RAR archive"
	case errors.Is(err, rardecode.ErrPlatformIntSize):
		return "archive requires 64-bit platform"
	default:
		return ""
	}
}

// ExtractWithRardecode extracts files from a RAR archive using pure Go rardecode.
// It returns all successfully extracted files even if some fail (partial extraction).
func ExtractWithRardecode(path string, cfg *config.Config) types.ExtractionResult {
	rc, err := rardecode.OpenReader(path, rardecode.MaxDictionarySize(cfg.MaxDictionarySize))
	if err != nil {
		return types.ExtractionResult{Error: fmt.Errorf("open archive: %w", err)}
	}
	defer rc.Close()

	var (
		files           []types.ExtractedFile
		partial         bool
		totalSize       int64
		totalPackedSize int64
		archiveErr      error
	)

	for {
		hdr, err := rc.Next()
		if err != nil {
			if err == io.EOF {
				break // Normal end of archive
			}
			archiveErr = err
			partial = true
			break // Archive-level error, stop iteration
		}

		if hdr.IsDir {
			continue
		}

		// Per-file size limit
		limited := io.LimitReader(&rc.Reader, cfg.MaxFileSize+1)
		var buf bytes.Buffer
		n, err := io.Copy(&buf, limited)
		if err != nil {
			// Per-file error: skip this file, continue to next
			partial = true
			continue
		}

		if n > cfg.MaxFileSize {
			partial = true
			continue
		}

		totalSize += n
		if hdr.PackedSize > 0 {
			totalPackedSize += hdr.PackedSize
		}

		if totalSize > cfg.MaxArchiveSize {
			partial = true
			archiveErr = fmt.Errorf("archive output exceeds %d byte limit", cfg.MaxArchiveSize)
			break
		}

		// Decompression ratio monitoring: log suspicious but don't abort
		if hdr.PackedSize > 0 && n > hdr.PackedSize*100 {
			log.Printf("suspicious decompression ratio for %q: %d bytes packed → %d bytes unpacked (%.0fx)",
				hdr.Name, hdr.PackedSize, n, float64(n)/float64(hdr.PackedSize))
		}

		files = append(files, types.ExtractedFile{
			Name: hdr.Name,
			Data: buf.Bytes(),
		})
	}

	// Archive-level ratio monitoring
	if totalPackedSize > 0 && totalSize > totalPackedSize*100 {
		log.Printf("suspicious archive decompression ratio for %q: %d packed → %d unpacked (%.0fx)",
			path, totalPackedSize, totalSize, float64(totalSize)/float64(totalPackedSize))
	}

	result := types.ExtractionResult{
		Files:   files,
		Partial: partial,
	}

	if archiveErr != nil && len(files) == 0 {
		result.Error = archiveErr
	} else if archiveErr != nil {
		// We got some files but hit an error — partial success
		result.Partial = true
	}

	return result
}
