package extract

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"cbr2cbz/internal/config"
	"cbr2cbz/internal/types"
)

// UnrarAvailable returns true if the unrar binary is on PATH.
func UnrarAvailable() bool {
	_, err := exec.LookPath("unrar")
	return err == nil
}

// unrar exit codes
const (
	unrarSuccess    = 0
	unrarWarning    = 1 // Non-fatal warning (some files may be OK)
	unrarFatalError = 2
	unrarCRCError   = 3 // CRC error — partial files may exist with -kb
	unrarWriteError = 5
	unrarOpenError  = 6
	unrarCreateErr  = 9
	unrarBadPwdErr  = 11
)

// ExtractWithUnrar extracts files using the external unrar binary with -kb flag
// for partial recovery of corrupt archives.
// Extracts to a temp directory in the same parent as the archive, reads files
// back using os.OpenRoot for traversal safety, then cleans up.
func ExtractWithUnrar(archivePath string, cfg *config.Config) types.ExtractionResult {
	archiveDir := filepath.Dir(archivePath)

	// Create temp dir in same directory as archive (avoids EXDEV issues)
	tmpDir, err := os.MkdirTemp(archiveDir, ".cbr2cbz-unrar-*")
	if err != nil {
		return types.ExtractionResult{Error: fmt.Errorf("create temp dir: %w", err)}
	}
	defer os.RemoveAll(tmpDir)

	// Run unrar:
	//   e     = extract without paths (flat)
	//   -kb   = keep broken files
	//   -p-   = don't prompt for password
	//   -o+   = overwrite existing
	//   -ierr = send errors to stderr
	//   -y    = yes to all prompts
	cmd := exec.Command("unrar", "e", "-kb", "-p-", "-o+", "-ierr", "-y",
		archivePath, tmpDir+string(os.PathSeparator))
	cmd.Stdout = nil
	cmd.Stderr = nil

	exitErr := cmd.Run()
	exitCode := 0
	if exitErr != nil {
		if ee, ok := exitErr.(*exec.ExitError); ok {
			exitCode = ee.ExitCode()
		} else {
			return types.ExtractionResult{Error: fmt.Errorf("run unrar: %w", exitErr)}
		}
	}

	// Exit codes that mean total failure — no usable files
	switch exitCode {
	case unrarFatalError, unrarWriteError, unrarOpenError, unrarCreateErr, unrarBadPwdErr:
		return types.ExtractionResult{
			Error: fmt.Errorf("unrar exit code %d", exitCode),
		}
	}

	// Read extracted files using os.OpenRoot for traversal safety
	files, err := readExtractedFiles(tmpDir, cfg)
	if err != nil {
		return types.ExtractionResult{Error: fmt.Errorf("read extracted files: %w", err)}
	}

	if len(files) == 0 {
		return types.ExtractionResult{
			Error: fmt.Errorf("unrar produced no files (exit code %d)", exitCode),
		}
	}

	return types.ExtractionResult{
		Files:   files,
		Partial: exitCode != unrarSuccess,
	}
}

// readExtractedFiles reads all files from a directory using os.OpenRoot
// for path traversal safety. Enforces per-file and total size limits.
func readExtractedFiles(dir string, cfg *config.Config) ([]types.ExtractedFile, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open root %q: %w", dir, err)
	}
	defer root.Close()

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read dir: %w", err)
	}

	var (
		files     []types.ExtractedFile
		totalSize int64
	)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		// Per-file size check
		if info.Size() > cfg.MaxFileSize {
			continue
		}

		// Total size check
		totalSize += info.Size()
		if totalSize > cfg.MaxArchiveSize {
			break
		}

		// Read via root for traversal safety
		f, err := root.Open(entry.Name())
		if err != nil {
			continue
		}
		data, err := io.ReadAll(f)
		f.Close()
		if err != nil {
			continue
		}

		files = append(files, types.ExtractedFile{
			Name: entry.Name(),
			Data: data,
		})
	}

	return files, nil
}
