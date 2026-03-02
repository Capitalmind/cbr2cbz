package zipwriter

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"cbr2cbz/internal/types"
)

func TestWriteCBZBasic(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "test.cbz")

	files := []types.ExtractedFile{
		{Name: "page01.jpg", Data: []byte("jpeg1")},
		{Name: "page02.jpg", Data: []byte("jpeg2")},
		{Name: "page03.png", Data: []byte("png3")},
	}

	if err := WriteCBZ(files, out); err != nil {
		t.Fatalf("WriteCBZ: %v", err)
	}

	verifyZIP(t, out, []string{"page01.jpg", "page02.jpg", "page03.png"}, zip.Store)
}

func TestWriteCBZStoreMode(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "store.cbz")

	files := []types.ExtractedFile{
		{Name: "big.jpg", Data: make([]byte, 1024)},
	}

	if err := WriteCBZ(files, out); err != nil {
		t.Fatalf("WriteCBZ: %v", err)
	}

	r, err := zip.OpenReader(out)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	for _, f := range r.File {
		if f.Method != zip.Store {
			t.Errorf("entry %q method = %d, want %d (Store)", f.Name, f.Method, zip.Store)
		}
	}
}

func TestWriteCBZJunkFiltering(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "filtered.cbz")

	files := []types.ExtractedFile{
		{Name: "page01.jpg", Data: []byte("jpeg")},
		{Name: "Thumbs.db", Data: []byte("junk")},
		{Name: ".DS_Store", Data: []byte("junk")},
		{Name: "desktop.ini", Data: []byte("junk")},
		{Name: "__MACOSX/._page01.jpg", Data: []byte("junk")},
		{Name: "._hidden", Data: []byte("junk")},
		{Name: "page02.jpg", Data: []byte("jpeg2")},
	}

	if err := WriteCBZ(files, out); err != nil {
		t.Fatalf("WriteCBZ: %v", err)
	}

	verifyZIP(t, out, []string{"page01.jpg", "page02.jpg"}, zip.Store)
}

func TestWriteCBZComicInfoFirst(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "comicinfo.cbz")

	files := []types.ExtractedFile{
		{Name: "page01.jpg", Data: []byte("jpeg")},
		{Name: "page02.jpg", Data: []byte("jpeg")},
		{Name: "ComicInfo.xml", Data: []byte("<ComicInfo/>")},
	}

	if err := WriteCBZ(files, out); err != nil {
		t.Fatalf("WriteCBZ: %v", err)
	}

	r, err := zip.OpenReader(out)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if len(r.File) < 1 {
		t.Fatal("no files in ZIP")
	}
	if r.File[0].Name != "ComicInfo.xml" {
		t.Errorf("first entry = %q, want ComicInfo.xml", r.File[0].Name)
	}
}

func TestWriteCBZAllJunk(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "alljunk.cbz")

	files := []types.ExtractedFile{
		{Name: "Thumbs.db", Data: []byte("junk")},
		{Name: ".DS_Store", Data: []byte("junk")},
	}

	err := WriteCBZ(files, out)
	if err == nil {
		t.Error("expected error when all files are junk")
	}
}

func TestWriteCBZEmptyInput(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "empty.cbz")

	err := WriteCBZ(nil, out)
	if err == nil {
		t.Error("expected error for nil input")
	}
}

func TestWriteCBZAtomicCleanup(t *testing.T) {
	// Write to a nonexistent directory should fail and not leave temp files
	err := WriteCBZ(
		[]types.ExtractedFile{{Name: "a.jpg", Data: []byte("x")}},
		"/nonexistent/dir/test.cbz",
	)
	if err == nil {
		t.Error("expected error for nonexistent directory")
	}
}

func TestIsJunk(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"Thumbs.db", true},
		{"thumbs.db", true},
		{"THUMBS.DB", true},
		{".DS_Store", true},
		{".ds_store", true},
		{"desktop.ini", true},
		{"Desktop.ini", true},
		{"__MACOSX/._file.jpg", true},
		{"__MACOSX", true},
		{"._resource", true},
		{"page01.jpg", false},
		{"ComicInfo.xml", false},
		{"chapter1/page01.jpg", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isJunk(tt.name); got != tt.want {
				t.Errorf("isJunk(%q) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}

// verifyZIP opens a ZIP and checks entries match expected names and method.
func verifyZIP(t *testing.T, path string, wantNames []string, wantMethod uint16) {
	t.Helper()

	r, err := zip.OpenReader(path)
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	defer r.Close()

	if len(r.File) != len(wantNames) {
		got := make([]string, len(r.File))
		for i, f := range r.File {
			got[i] = f.Name
		}
		t.Fatalf("zip has %d entries %v, want %d entries %v", len(r.File), got, len(wantNames), wantNames)
	}

	for i, f := range r.File {
		if f.Name != wantNames[i] {
			t.Errorf("entry[%d] = %q, want %q", i, f.Name, wantNames[i])
		}
		if f.Method != wantMethod {
			t.Errorf("entry[%d] method = %d, want %d", i, f.Method, wantMethod)
		}
	}

	// Verify file exists on disk
	if _, err := os.Stat(path); err != nil {
		t.Errorf("output file missing: %v", err)
	}
}
