package magic

import (
	"io"
	"os"

	"cbr2cbz/internal/types"
)

// Magic byte signatures.
var (
	// RAR4: "Rar!\x1a\x07\x00"
	sigRAR4 = []byte{0x52, 0x61, 0x72, 0x21, 0x1a, 0x07, 0x00}
	// RAR5: "Rar!\x1a\x07\x01\x00"
	sigRAR5 = []byte{0x52, 0x61, 0x72, 0x21, 0x1a, 0x07, 0x01, 0x00}
	// ZIP: "PK\x03\x04"
	sigZIP = []byte{0x50, 0x4b, 0x03, 0x04}
)

// Detect reads the first bytes of the file at path and returns its archive type.
func Detect(path string) (types.ArchiveType, error) {
	f, err := os.Open(path)
	if err != nil {
		return types.ArchiveUnknown, err
	}
	defer f.Close()

	return DetectReader(f)
}

// DetectReader reads the first bytes from r and returns the archive type.
func DetectReader(r io.Reader) (types.ArchiveType, error) {
	buf := make([]byte, 8)
	n, err := io.ReadFull(r, buf)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return types.ArchiveUnknown, err
	}
	buf = buf[:n]

	return DetectBytes(buf), nil
}

// DetectBytes classifies archive type from raw header bytes.
func DetectBytes(buf []byte) types.ArchiveType {
	if len(buf) >= 8 && equal(buf[:8], sigRAR5) {
		return types.ArchiveRAR5
	}
	if len(buf) >= 7 && equal(buf[:7], sigRAR4) {
		return types.ArchiveRAR4
	}
	if len(buf) >= 4 && equal(buf[:4], sigZIP) {
		return types.ArchiveZIP
	}
	return types.ArchiveUnknown
}

func equal(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
