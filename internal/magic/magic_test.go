package magic

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"cbr2cbz/internal/types"
)

func TestDetectBytes(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want types.ArchiveType
	}{
		{
			name: "RAR4",
			data: []byte{0x52, 0x61, 0x72, 0x21, 0x1a, 0x07, 0x00, 0xff},
			want: types.ArchiveRAR4,
		},
		{
			name: "RAR5",
			data: []byte{0x52, 0x61, 0x72, 0x21, 0x1a, 0x07, 0x01, 0x00},
			want: types.ArchiveRAR5,
		},
		{
			name: "ZIP",
			data: []byte{0x50, 0x4b, 0x03, 0x04, 0x00, 0x00, 0x00, 0x00},
			want: types.ArchiveZIP,
		},
		{
			name: "unknown - text file",
			data: []byte("Hello, World!"),
			want: types.ArchiveUnknown,
		},
		{
			name: "unknown - empty",
			data: []byte{},
			want: types.ArchiveUnknown,
		},
		{
			name: "too short for RAR but has ZIP prefix",
			data: []byte{0x50, 0x4b, 0x03, 0x04},
			want: types.ArchiveZIP,
		},
		{
			name: "RAR4 exact 7 bytes",
			data: []byte{0x52, 0x61, 0x72, 0x21, 0x1a, 0x07, 0x00},
			want: types.ArchiveRAR4,
		},
		{
			name: "partial RAR signature - only 3 bytes",
			data: []byte{0x52, 0x61, 0x72},
			want: types.ArchiveUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DetectBytes(tt.data)
			if got != tt.want {
				t.Errorf("DetectBytes() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDetectReader(t *testing.T) {
	data := []byte{0x52, 0x61, 0x72, 0x21, 0x1a, 0x07, 0x01, 0x00, 0xDE, 0xAD}
	r := bytes.NewReader(data)
	got, err := DetectReader(r)
	if err != nil {
		t.Fatalf("DetectReader() error: %v", err)
	}
	if got != types.ArchiveRAR5 {
		t.Errorf("DetectReader() = %v, want RAR5", got)
	}
}

func TestDetect(t *testing.T) {
	// Write a temp file with ZIP magic and test Detect()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.cbr")
	data := []byte{0x50, 0x4b, 0x03, 0x04, 0x00, 0x00}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	got, err := Detect(path)
	if err != nil {
		t.Fatalf("Detect() error: %v", err)
	}
	if got != types.ArchiveZIP {
		t.Errorf("Detect() = %v, want ZIP", got)
	}
}

func TestDetectNonexistent(t *testing.T) {
	_, err := Detect("/nonexistent/path/file.cbr")
	if err == nil {
		t.Error("Detect() should return error for nonexistent file")
	}
}

func TestDetectEmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.cbr")
	if err := os.WriteFile(path, []byte{}, 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	got, err := Detect(path)
	if err != nil {
		t.Fatalf("Detect() error: %v", err)
	}
	if got != types.ArchiveUnknown {
		t.Errorf("Detect() = %v, want Unknown", got)
	}
}
