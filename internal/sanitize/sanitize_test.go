package sanitize

import (
	"strings"
	"testing"
	"unicode/utf8"

	"cbr2cbz/internal/types"

	"golang.org/x/text/encoding/japanese"
)

func TestSanitizeFilesBasic(t *testing.T) {
	files := []types.ExtractedFile{
		{Name: "page01.jpg", Data: []byte("a")},
		{Name: "page02.jpg", Data: []byte("b")},
	}
	result := SanitizeFiles(files)
	if len(result) != 2 {
		t.Fatalf("got %d files, want 2", len(result))
	}
	if result[0].Name != "page01.jpg" {
		t.Errorf("file[0] = %q, want page01.jpg", result[0].Name)
	}
}

func TestSanitizeFilesFlattening(t *testing.T) {
	files := []types.ExtractedFile{
		{Name: "chapter1/page01.jpg", Data: []byte("a")},
		{Name: "chapter2\\page01.jpg", Data: []byte("b")},
	}
	result := SanitizeFiles(files)
	if len(result) != 2 {
		t.Fatalf("got %d files, want 2", len(result))
	}
	// Both should be flattened, but deduplicated
	if result[0].Name != "page01.jpg" {
		t.Errorf("file[0] = %q, want page01.jpg", result[0].Name)
	}
	if result[1].Name != "page01_2.jpg" {
		t.Errorf("file[1] = %q, want page01_2.jpg", result[1].Name)
	}
}

func TestSanitizeFilesDuplicates(t *testing.T) {
	files := []types.ExtractedFile{
		{Name: "page.jpg", Data: []byte("a")},
		{Name: "PAGE.jpg", Data: []byte("b")},  // case-insensitive dup
		{Name: "page.jpg", Data: []byte("c")},   // exact dup
	}
	result := SanitizeFiles(files)
	if len(result) != 3 {
		t.Fatalf("got %d files, want 3", len(result))
	}
	names := make(map[string]bool)
	for _, f := range result {
		lower := strings.ToLower(f.Name)
		if names[lower] {
			t.Errorf("duplicate name after sanitization: %q", f.Name)
		}
		names[lower] = true
	}
}

func TestSanitizeFilesShiftJIS(t *testing.T) {
	// Encode "テスト.jpg" in Shift-JIS
	encoder := japanese.ShiftJIS.NewEncoder()
	sjisBytes, err := encoder.Bytes([]byte("テスト.jpg"))
	if err != nil {
		t.Fatalf("encode shift-jis: %v", err)
	}

	files := []types.ExtractedFile{
		{Name: string(sjisBytes), Data: []byte("a")},
	}
	result := SanitizeFiles(files)
	if len(result) != 1 {
		t.Fatalf("got %d files, want 1", len(result))
	}
	if !utf8.ValidString(result[0].Name) {
		t.Errorf("name not valid UTF-8: %q", result[0].Name)
	}
	if !strings.Contains(result[0].Name, "テスト") {
		t.Errorf("name %q doesn't contain テスト", result[0].Name)
	}
}

func TestSanitizeFilesLongName(t *testing.T) {
	// 300-byte filename
	longName := strings.Repeat("a", 296) + ".jpg"
	files := []types.ExtractedFile{
		{Name: longName, Data: []byte("a")},
	}
	result := SanitizeFiles(files)
	if len(result) != 1 {
		t.Fatalf("got %d files, want 1", len(result))
	}
	if len(result[0].Name) > 255 {
		t.Errorf("name length = %d, want <= 255", len(result[0].Name))
	}
	if !strings.HasSuffix(result[0].Name, ".jpg") {
		t.Errorf("extension lost: %q", result[0].Name)
	}
}

func TestSanitizeFilesLongNameUTF8(t *testing.T) {
	// Multi-byte chars: each "日" is 3 bytes
	longName := strings.Repeat("日", 90) + ".jpg" // 270 + 4 = 274 bytes
	files := []types.ExtractedFile{
		{Name: longName, Data: []byte("a")},
	}
	result := SanitizeFiles(files)
	if len(result) != 1 {
		t.Fatalf("got %d files, want 1", len(result))
	}
	if len(result[0].Name) > 255 {
		t.Errorf("name length = %d bytes, want <= 255", len(result[0].Name))
	}
	if !utf8.ValidString(result[0].Name) {
		t.Error("truncated name not valid UTF-8")
	}
	if !strings.HasSuffix(result[0].Name, ".jpg") {
		t.Errorf("extension lost: %q", result[0].Name)
	}
}

func TestSanitizeFilesTraversal(t *testing.T) {
	files := []types.ExtractedFile{
		{Name: "../../../etc/passwd", Data: []byte("a")},
		{Name: "..\\..\\windows\\system32\\config", Data: []byte("b")},
	}
	result := SanitizeFiles(files)
	for _, f := range result {
		if strings.Contains(f.Name, "..") {
			t.Errorf("traversal not stripped: %q", f.Name)
		}
		if strings.HasPrefix(f.Name, "/") {
			t.Errorf("absolute path not stripped: %q", f.Name)
		}
	}
}

func TestSanitizeFilesEmptyAfterSanitize(t *testing.T) {
	files := []types.ExtractedFile{
		{Name: "../../../", Data: []byte("a")},
		{Name: ".", Data: []byte("b")},
		{Name: "", Data: []byte("c")},
	}
	result := SanitizeFiles(files)
	if len(result) != 0 {
		names := make([]string, len(result))
		for i, f := range result {
			names[i] = f.Name
		}
		t.Errorf("expected 0 files, got %d: %v", len(result), names)
	}
}

func TestSanitizeFilesIllegalChars(t *testing.T) {
	files := []types.ExtractedFile{
		{Name: "file:name<test>.jpg", Data: []byte("a")},
		{Name: "null\x00byte.jpg", Data: []byte("b")},
		{Name: "ctrl\x01char.jpg", Data: []byte("c")},
	}
	result := SanitizeFiles(files)
	for _, f := range result {
		if strings.ContainsAny(f.Name, ":<>\"\\|?*\x00") {
			t.Errorf("illegal chars remaining: %q", f.Name)
		}
	}
}

func TestStripTraversal(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{"normal.jpg", "normal.jpg"},
		{"../evil.jpg", "evil.jpg"},
		{"../../etc/passwd", "etc/passwd"},
		{"./current.jpg", "current.jpg"},
		{"/absolute.jpg", "absolute.jpg"},
	}
	for _, tt := range tests {
		got := stripTraversal(tt.input)
		if got != tt.want {
			t.Errorf("stripTraversal(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestTruncateName(t *testing.T) {
	// Short name — no change
	if got := truncateName("short.jpg"); got != "short.jpg" {
		t.Errorf("truncateName(short) = %q", got)
	}

	// Exactly 255 — no change
	name255 := strings.Repeat("x", 251) + ".jpg"
	if got := truncateName(name255); got != name255 {
		t.Errorf("truncateName(255) changed the name")
	}

	// 300 bytes — truncated
	name300 := strings.Repeat("x", 296) + ".jpg"
	got := truncateName(name300)
	if len(got) > 255 {
		t.Errorf("truncateName(300) = %d bytes, want <= 255", len(got))
	}
	if !strings.HasSuffix(got, ".jpg") {
		t.Errorf("extension lost: %q", got)
	}
}
