package zipwriter

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"cbr2cbz/internal/syserr"
	"cbr2cbz/internal/types"
)

// junkFiles that should be excluded from CBZ archives.
var junkNames = map[string]bool{
	"thumbs.db":  true,
	".ds_store":  true,
	"desktop.ini": true,
}

// isJunk returns true if the filename should be filtered out of the CBZ.
func isJunk(name string) bool {
	base := strings.ToLower(filepath.Base(name))
	if junkNames[base] {
		return true
	}
	// __MACOSX directory entries
	if strings.HasPrefix(name, "__MACOSX/") || name == "__MACOSX" {
		return true
	}
	// macOS resource fork files (._*)
	if strings.HasPrefix(base, "._") {
		return true
	}
	return false
}

// sortFilesForCBZ sorts files so ComicInfo.xml comes first, then alphabetical.
func sortFilesForCBZ(files []types.ExtractedFile) {
	sort.SliceStable(files, func(i, j int) bool {
		iIsComicInfo := strings.EqualFold(files[i].Name, "ComicInfo.xml")
		jIsComicInfo := strings.EqualFold(files[j].Name, "ComicInfo.xml")
		if iIsComicInfo != jIsComicInfo {
			return iIsComicInfo
		}
		return files[i].Name < files[j].Name
	})
}

// WriteCBZ creates a CBZ (ZIP) archive at outputPath from the given files.
// Uses store mode (no compression), sets UTF-8 flag, filters junk files,
// and ensures ComicInfo.xml is the first entry.
// Writes to a temp file in the same directory, then atomically renames.
func WriteCBZ(files []types.ExtractedFile, outputPath string) error {
	// Filter junk files
	var clean []types.ExtractedFile
	for _, f := range files {
		if !isJunk(f.Name) {
			clean = append(clean, f)
		}
	}

	if len(clean) == 0 {
		return fmt.Errorf("no files to write after junk filtering")
	}

	sortFilesForCBZ(clean)

	// Create temp file in the same directory as output (avoids EXDEV on rename)
	dir := filepath.Dir(outputPath)
	tmp, err := os.CreateTemp(dir, ".cbr2cbz-*.tmp")
	if err != nil {
		return syserr.Wrap("create temp file", err)
	}
	tmpPath := tmp.Name()

	// Clean up on any error path
	success := false
	defer func() {
		if !success {
			tmp.Close()
			os.Remove(tmpPath)
		}
	}()

	zw := zip.NewWriter(tmp)

	for _, f := range clean {
		// Store mode (no compression), UTF-8 flag is set by default in Go's archive/zip
		hdr := &zip.FileHeader{
			Name:   f.Name,
			Method: zip.Store,
		}
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return fmt.Errorf("create zip entry %q: %w", f.Name, err)
		}
		if _, err := w.Write(f.Data); err != nil {
			return fmt.Errorf("write zip entry %q: %w", f.Name, err)
		}
	}

	// Close ZIP writer first (flushes central directory)
	if err := zw.Close(); err != nil {
		return fmt.Errorf("close zip writer: %w", err)
	}

	// Close the underlying file — check error (critical for NAS mounts)
	if err := tmp.Close(); err != nil {
		return syserr.Wrap("close temp file", err)
	}

	// Atomic rename
	if err := os.Rename(tmpPath, outputPath); err != nil {
		return syserr.Wrap("rename temp to output", err)
	}

	success = true
	return nil
}
