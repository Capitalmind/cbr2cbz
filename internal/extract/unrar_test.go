package extract

import (
	"os"
	"path/filepath"
	"testing"

	"cbr2cbz/internal/config"
)

func skipIfNoUnrar(t *testing.T) {
	t.Helper()
	if !UnrarAvailable() {
		t.Skip("unrar binary not available")
	}
}

func TestUnrarAvailable(t *testing.T) {
	// Just verify the function doesn't panic
	_ = UnrarAvailable()
}

func TestExtractWithUnrarNonexistent(t *testing.T) {
	skipIfNoUnrar(t)
	cfg := testConfig()
	result := ExtractWithUnrar("/nonexistent/file.rar", cfg)
	if result.Error == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestExtractWithUnrarNotRAR(t *testing.T) {
	skipIfNoUnrar(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "notrar.cbr")
	if err := os.WriteFile(path, []byte("this is not a rar file"), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := testConfig()
	result := ExtractWithUnrar(path, cfg)
	// unrar should fail or return 0 files
	if len(result.Files) > 0 {
		t.Errorf("expected 0 files from non-RAR, got %d", len(result.Files))
	}
}

func TestExtractWithUnrarEmptyFile(t *testing.T) {
	skipIfNoUnrar(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.cbr")
	if err := os.WriteFile(path, []byte{}, 0644); err != nil {
		t.Fatal(err)
	}

	cfg := testConfig()
	result := ExtractWithUnrar(path, cfg)
	if result.Error == nil && len(result.Files) > 0 {
		t.Error("expected error or 0 files for empty file")
	}
}

func TestReadExtractedFiles(t *testing.T) {
	dir := t.TempDir()
	// Create some test files
	for _, name := range []string{"page01.jpg", "page02.jpg", "page03.png"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("data-"+name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	// Create a subdirectory (should be skipped)
	os.Mkdir(filepath.Join(dir, "subdir"), 0755)

	cfg := testConfig()
	files, err := readExtractedFiles(dir, cfg)
	if err != nil {
		t.Fatalf("readExtractedFiles: %v", err)
	}
	if len(files) != 3 {
		t.Errorf("got %d files, want 3", len(files))
	}
}

func TestReadExtractedFilesPerFileSizeLimit(t *testing.T) {
	dir := t.TempDir()
	// Create a file that exceeds the per-file limit
	cfg := &config.Config{
		MaxFileSize:    10,
		MaxArchiveSize: 1 << 30,
	}
	if err := os.WriteFile(filepath.Join(dir, "big.jpg"), make([]byte, 20), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "small.jpg"), []byte("ok"), 0644); err != nil {
		t.Fatal(err)
	}

	files, err := readExtractedFiles(dir, cfg)
	if err != nil {
		t.Fatalf("readExtractedFiles: %v", err)
	}
	if len(files) != 1 {
		t.Errorf("got %d files, want 1 (big file should be skipped)", len(files))
	}
}

func TestReadExtractedFilesTotalSizeLimit(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Config{
		MaxFileSize:    100,
		MaxArchiveSize: 15, // Only 15 bytes total
	}
	// Each file is 10 bytes
	for _, name := range []string{"a.jpg", "b.jpg", "c.jpg"} {
		if err := os.WriteFile(filepath.Join(dir, name), make([]byte, 10), 0644); err != nil {
			t.Fatal(err)
		}
	}

	files, err := readExtractedFiles(dir, cfg)
	if err != nil {
		t.Fatalf("readExtractedFiles: %v", err)
	}
	// Should get at most 1 file (10 bytes fits, second would push to 20 > 15)
	if len(files) > 1 {
		t.Errorf("got %d files, expected at most 1 with 15 byte total limit", len(files))
	}
}

func TestReadExtractedFilesEmptyDir(t *testing.T) {
	dir := t.TempDir()
	cfg := testConfig()
	files, err := readExtractedFiles(dir, cfg)
	if err != nil {
		t.Fatalf("readExtractedFiles: %v", err)
	}
	if len(files) != 0 {
		t.Errorf("got %d files from empty dir, want 0", len(files))
	}
}
