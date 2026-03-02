package sanitize

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"cbr2cbz/internal/types"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/transform"
)

const maxNameBytes = 255

// SanitizeFiles processes extracted files through the full sanitization pipeline:
// normalize separators → flatten → transcode non-UTF-8 → strip traversal →
// replace illegal chars → truncate → deduplicate.
func SanitizeFiles(files []types.ExtractedFile) []types.ExtractedFile {
	result := make([]types.ExtractedFile, 0, len(files))
	seen := make(map[string]int) // lowercase name → count for dedup

	for _, f := range files {
		name := f.Name

		// 1. Normalize path separators (RAR may use backslash)
		name = strings.ReplaceAll(name, "\\", "/")

		// 2. Flatten — take only the base filename
		name = filepath.Base(name)

		// 3. Transcode non-UTF-8 names
		if !utf8.ValidString(name) {
			name = transcodeToUTF8(name)
		}

		// 4. Strip path traversal components
		name = stripTraversal(name)

		// 5. Replace illegal/problematic characters
		name = replaceIllegalChars(name)

		// 6. Skip if name is empty after sanitization
		if name == "" || name == "." {
			continue
		}

		// 7. Truncate to 255 bytes preserving extension
		name = truncateName(name)

		// 8. Deduplicate
		lower := strings.ToLower(name)
		if count, exists := seen[lower]; exists {
			seen[lower] = count + 1
			ext := filepath.Ext(name)
			base := strings.TrimSuffix(name, ext)
			name = fmt.Sprintf("%s_%d%s", base, count+1, ext)
		} else {
			seen[lower] = 1
		}

		result = append(result, types.ExtractedFile{
			Name: name,
			Data: f.Data,
		})
	}

	return result
}

// transcodeToUTF8 tries Shift-JIS then EUC-JP encoding, falling back to
// replacement characters for undecodable bytes.
func transcodeToUTF8(s string) string {
	// Try Shift-JIS first (most common for Japanese manga CBR)
	if decoded, err := decodeString(s, japanese.ShiftJIS); err == nil {
		return decoded
	}

	// Try EUC-JP
	if decoded, err := decodeString(s, japanese.EUCJP); err == nil {
		return decoded
	}

	// Fallback: replace non-UTF-8 bytes with replacement character
	return replaceInvalidUTF8(s)
}

func decodeString(s string, enc interface{ NewDecoder() *encoding.Decoder }) (string, error) {
	decoder := enc.NewDecoder()
	result, _, err := transform.String(decoder, s)
	if err != nil {
		return "", err
	}
	// Verify the result is valid UTF-8
	if !utf8.ValidString(result) {
		return "", fmt.Errorf("decoded string is not valid UTF-8")
	}
	return result, nil
}

func replaceInvalidUTF8(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			b.WriteRune('\uFFFD')
		} else {
			b.WriteRune(r)
		}
		i += size
	}
	return b.String()
}

// stripTraversal removes path traversal components.
func stripTraversal(name string) string {
	// Remove leading dots and slashes
	name = strings.TrimLeft(name, "./")
	// Remove .. components
	name = strings.ReplaceAll(name, "..", "")
	// Clean up any resulting double separators
	for strings.Contains(name, "//") {
		name = strings.ReplaceAll(name, "//", "/")
	}
	return strings.TrimSpace(name)
}

// replaceIllegalChars replaces characters that are problematic on filesystems.
func replaceIllegalChars(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch r {
		case '\x00': // null byte
			continue
		case '/', '\\': // path separators (shouldn't appear after flatten)
			b.WriteRune('_')
		case ':': // NTFS alternate data stream, problematic on CIFS
			b.WriteRune('_')
		case '<', '>', '"', '|', '?', '*': // Windows-illegal chars (common on NAS)
			b.WriteRune('_')
		default:
			// Control characters (0x01-0x1f)
			if r < 0x20 {
				continue
			}
			b.WriteRune(r)
		}
	}
	return b.String()
}

// truncateName truncates a filename to maxNameBytes, preserving the extension.
func truncateName(name string) string {
	if len(name) <= maxNameBytes {
		return name
	}

	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)

	// Ensure extension fits
	if len(ext) >= maxNameBytes {
		// Pathological case: extension itself is too long
		ext = ext[:maxNameBytes-1]
		return ext
	}

	maxBase := maxNameBytes - len(ext)
	// Truncate base at a valid UTF-8 boundary
	base = truncateUTF8(base, maxBase)

	return base + ext
}

// truncateUTF8 truncates s to at most maxBytes, respecting UTF-8 boundaries.
func truncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	// Walk backwards from the cut point to find a valid UTF-8 boundary
	for maxBytes > 0 && !utf8.RuneStart(s[maxBytes]) {
		maxBytes--
	}
	return s[:maxBytes]
}
