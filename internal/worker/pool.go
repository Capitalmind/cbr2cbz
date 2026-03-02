package worker

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"cbr2cbz/internal/config"
	"cbr2cbz/internal/converter"
	"cbr2cbz/internal/types"
)

// ProgressFunc is called for each file as it completes.
// index is 0-based, total is the total file count.
type ProgressFunc func(index int, total int, result types.FileResult)

// CollectCBRFiles walks the given paths and collects all .cbr files.
// Directories are walked recursively; files are added directly.
// Deduplicates by absolute path.
func CollectCBRFiles(paths []string) ([]string, error) {
	seen := make(map[string]bool)
	var files []string

	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			continue // Skip inaccessible paths (already validated in config)
		}

		if !info.IsDir() {
			abs, err := filepath.Abs(p)
			if err != nil {
				abs = p
			}
			if !seen[abs] {
				seen[abs] = true
				files = append(files, p)
			}
			continue
		}

		// Walk directory
		filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // Skip errors, continue walking
			}
			if d.IsDir() {
				return nil
			}
			if !strings.HasSuffix(strings.ToLower(path), ".cbr") {
				return nil
			}
			abs, err := filepath.Abs(path)
			if err != nil {
				abs = path
			}
			if !seen[abs] {
				seen[abs] = true
				files = append(files, path)
			}
			return nil
		})
	}

	return files, nil
}

// SortBySize sorts file paths by file size (ascending).
// Files that can't be stat'd are sorted to the end.
func SortBySize(files []string) {
	sort.SliceStable(files, func(i, j int) bool {
		si, ei := os.Stat(files[i])
		sj, ej := os.Stat(files[j])
		if ei != nil {
			return false
		}
		if ej != nil {
			return true
		}
		return si.Size() < sj.Size()
	})
}

// ProcessBatch converts all given .cbr files using a bounded worker pool.
func ProcessBatch(files []string, cfg *config.Config, progress ProgressFunc) types.BatchResult {
	total := len(files)
	results := make([]types.FileResult, total)

	sem := make(chan struct{}, cfg.Workers)
	var wg sync.WaitGroup
	var mu sync.Mutex
	completed := 0

	for i, file := range files {
		wg.Add(1)
		sem <- struct{}{} // Acquire semaphore slot

		go func(idx int, path string) {
			defer wg.Done()
			defer func() { <-sem }() // Release semaphore slot

			result := converter.ConvertFile(path, cfg)
			results[idx] = result

			if progress != nil {
				mu.Lock()
				completed++
				progress(completed-1, total, result)
				mu.Unlock()
			}
		}(i, file)
	}

	wg.Wait()

	return types.BatchResult{Results: results}
}
