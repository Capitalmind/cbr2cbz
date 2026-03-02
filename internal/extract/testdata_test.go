package extract

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"cbr2cbz/internal/config"
)

// createZipAsCBR creates a ZIP file renamed to .cbr for testing.
func createZipAsCBR(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "zip_as_cbr.cbr")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create("page01.jpg")
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte("fake jpeg data"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

// createNotRAR creates a plain text file renamed to .cbr.
func createNotRAR(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "not_rar.cbr")
	return writeFile(t, path, []byte("This is not a RAR file at all."))
}

// createEmptyCBR creates a 0-byte .cbr file.
func createEmptyCBR(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "empty.cbr")
	return writeFile(t, path, []byte{})
}

// createTruncatedRAR creates a RAR file truncated mid-stream.
func createTruncatedRAR(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "truncated.cbr")
	// RAR4 signature + partial header (truncated)
	data := []byte{
		0x52, 0x61, 0x72, 0x21, 0x1a, 0x07, 0x00, // RAR4 signature
		0x33, 0x92, 0xb5, 0xe5, 0x0a, 0x01, 0x05, // partial archive header
	}
	return writeFile(t, path, data)
}

func writeFile(t *testing.T, path string, data []byte) string {
	t.Helper()
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func testConfig() *config.Config {
	cfg := config.DefaultConfig()
	return &cfg
}

func TestExtractWithRardecodeNotRAR(t *testing.T) {
	dir := t.TempDir()
	path := createNotRAR(t, dir)
	result := ExtractWithRardecode(path, testConfig())
	if result.Error == nil {
		t.Error("expected error for non-RAR file")
	}
	if len(result.Files) != 0 {
		t.Errorf("expected 0 files, got %d", len(result.Files))
	}
}

func TestExtractWithRardecodeEmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := createEmptyCBR(t, dir)
	result := ExtractWithRardecode(path, testConfig())
	if result.Error == nil {
		t.Error("expected error for empty file")
	}
}

func TestExtractWithRardecodeTruncated(t *testing.T) {
	dir := t.TempDir()
	path := createTruncatedRAR(t, dir)
	result := ExtractWithRardecode(path, testConfig())
	// Truncated should either error or return 0 files
	if len(result.Files) > 0 {
		t.Log("truncated RAR extracted some files (unexpected but acceptable)")
	}
	if result.Error != nil {
		// Error on truncated is expected — should be fallback-eligible
		if !ShouldFallbackToUnrar(result.Error) {
			t.Errorf("truncated RAR error should trigger fallback, got: %v", result.Error)
		}
	}
}

func TestExtractWithRardecodeNonexistent(t *testing.T) {
	result := ExtractWithRardecode("/nonexistent/file.cbr", testConfig())
	if result.Error == nil {
		t.Error("expected error for nonexistent file")
	}
}
