package worker

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"cbr2cbz/internal/config"
	"cbr2cbz/internal/types"
)

func TestCollectCBRFilesFromDir(t *testing.T) {
	dir := t.TempDir()

	// Create some .cbr files and non-cbr files
	for _, name := range []string{"comic1.cbr", "comic2.CBR", "comic3.Cbr", "readme.txt", "image.jpg"} {
		os.WriteFile(filepath.Join(dir, name), []byte("data"), 0644)
	}
	// Create nested dir with cbr
	sub := filepath.Join(dir, "subdir")
	os.Mkdir(sub, 0755)
	os.WriteFile(filepath.Join(sub, "nested.cbr"), []byte("data"), 0644)

	files, err := CollectCBRFiles([]string{dir})
	if err != nil {
		t.Fatalf("CollectCBRFiles: %v", err)
	}

	if len(files) != 4 {
		t.Errorf("got %d files, want 4 (comic1.cbr, comic2.CBR, comic3.Cbr, nested.cbr)", len(files))
		for _, f := range files {
			t.Logf("  %s", f)
		}
	}
}

func TestCollectCBRFilesDedup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "comic.cbr")
	os.WriteFile(path, []byte("data"), 0644)

	// Pass the same file twice and the directory
	files, err := CollectCBRFiles([]string{path, path, dir})
	if err != nil {
		t.Fatalf("CollectCBRFiles: %v", err)
	}
	if len(files) != 1 {
		t.Errorf("got %d files, want 1 (dedup)", len(files))
	}
}

func TestCollectCBRFilesDirect(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "single.cbr")
	os.WriteFile(path, []byte("data"), 0644)

	files, err := CollectCBRFiles([]string{path})
	if err != nil {
		t.Fatalf("CollectCBRFiles: %v", err)
	}
	if len(files) != 1 {
		t.Errorf("got %d files, want 1", len(files))
	}
}

func TestProcessBatchZIPRename(t *testing.T) {
	dir := t.TempDir()

	// Create a ZIP file disguised as .cbr
	cbrPath := filepath.Join(dir, "actually_zip.cbr")
	createTestZIP(t, cbrPath)

	cfg := config.DefaultConfig()
	cfg.Workers = 1

	var progressCalls int
	batch := ProcessBatch([]string{cbrPath}, &cfg, func(idx, total int, r types.FileResult) {
		progressCalls++
	})

	if batch.Total() != 1 {
		t.Fatalf("total = %d, want 1", batch.Total())
	}
	if batch.Results[0].Result != types.RENAMED {
		t.Errorf("result = %v, want RENAMED", batch.Results[0].Result)
	}
	if progressCalls != 1 {
		t.Errorf("progress called %d times, want 1", progressCalls)
	}

	// Verify the .cbz exists
	cbzPath := filepath.Join(dir, "actually_zip.cbz")
	if _, err := os.Stat(cbzPath); err != nil {
		t.Errorf("cbz file not found: %v", err)
	}
}

func TestProcessBatchSkipExisting(t *testing.T) {
	dir := t.TempDir()
	cbrPath := filepath.Join(dir, "comic.cbr")
	cbzPath := filepath.Join(dir, "comic.cbz")

	os.WriteFile(cbrPath, []byte("rar data"), 0644)
	os.WriteFile(cbzPath, []byte("existing cbz"), 0644)

	cfg := config.DefaultConfig()
	cfg.Workers = 1

	batch := ProcessBatch([]string{cbrPath}, &cfg, nil)
	if batch.Results[0].Result != types.SKIPPED {
		t.Errorf("result = %v, want SKIPPED", batch.Results[0].Result)
	}
}

func TestProcessBatchNotRAR(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notrar.cbr")
	os.WriteFile(path, []byte("this is plain text not a rar file at all"), 0644)

	cfg := config.DefaultConfig()
	cfg.Workers = 1

	batch := ProcessBatch([]string{path}, &cfg, nil)
	if batch.Results[0].Result != types.ERROR {
		t.Errorf("result = %v, want ERROR", batch.Results[0].Result)
	}
}

func TestProcessBatchParallel(t *testing.T) {
	dir := t.TempDir()

	// Create multiple ZIP-as-CBR files (quick to process)
	var paths []string
	for i := 0; i < 10; i++ {
		p := filepath.Join(dir, fmt.Sprintf("comic%02d.cbr", i))
		createTestZIP(t, p)
		paths = append(paths, p)
	}

	cfg := config.DefaultConfig()
	cfg.Workers = 4

	batch := ProcessBatch(paths, &cfg, nil)
	if batch.Total() != 10 {
		t.Fatalf("total = %d, want 10", batch.Total())
	}
	renamed := batch.CountByResult(types.RENAMED)
	if renamed != 10 {
		t.Errorf("renamed = %d, want 10", renamed)
	}
}

func createTestZIP(t *testing.T, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create("page01.jpg")
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte("fake jpeg"))
	zw.Close()
	f.Close()
}
