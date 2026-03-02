package extract

import (
	"errors"
	"testing"

	"github.com/nwaples/rardecode/v2"
)

func TestShouldFallbackToUnrar(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil error", nil, false},
		{"encrypted archive", rardecode.ErrArchiveEncrypted, false},
		{"encrypted files", rardecode.ErrArchivedFileEncrypted, false},
		{"bad password", rardecode.ErrBadPassword, false},
		{"dictionary too large", rardecode.ErrDictionaryTooLarge, false},
		{"unknown version", rardecode.ErrUnknownVersion, false},
		{"no archive block", rardecode.ErrNoArchiveBlock, false},
		{"no signature", rardecode.ErrNoSig, false},
		{"platform int size", rardecode.ErrPlatformIntSize, false},

		// Corruption-class errors → should fallback
		{"bad header CRC", rardecode.ErrBadHeaderCRC, true},
		{"corrupt block header", rardecode.ErrCorruptBlockHeader, true},
		{"bad file checksum", rardecode.ErrBadFileChecksum, true},
		{"decoder out of data", rardecode.ErrDecoderOutOfData, true},
		{"unexpected arc end", rardecode.ErrUnexpectedArcEnd, true},
		{"multi volume", rardecode.ErrMultiVolume, true},
		{"corrupt file header", rardecode.ErrCorruptFileHeader, true},
		{"short file", rardecode.ErrShortFile, true},
		{"unknown decoder", rardecode.ErrUnknownDecoder, true},
		{"unknown error", errors.New("something unexpected"), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ShouldFallbackToUnrar(tt.err)
			if got != tt.want {
				t.Errorf("ShouldFallbackToUnrar(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestIsSkipError(t *testing.T) {
	if !isSkipError(rardecode.ErrArchiveEncrypted) {
		t.Error("ErrArchiveEncrypted should be a skip error")
	}
	if isSkipError(rardecode.ErrBadHeaderCRC) {
		t.Error("ErrBadHeaderCRC should not be a skip error")
	}
	if isSkipError(errors.New("random error")) {
		t.Error("random error should not be a skip error")
	}
}

func TestSkipReason(t *testing.T) {
	tests := []struct {
		err      error
		wantNon  bool // true if we expect a non-empty reason
	}{
		{rardecode.ErrArchiveEncrypted, true},
		{rardecode.ErrArchivedFileEncrypted, true},
		{rardecode.ErrBadPassword, true},
		{rardecode.ErrDictionaryTooLarge, true},
		{rardecode.ErrUnknownVersion, true},
		{rardecode.ErrNoArchiveBlock, true},
		{rardecode.ErrNoSig, true},
		{rardecode.ErrPlatformIntSize, true},
		{rardecode.ErrBadHeaderCRC, false},      // corruption, not skip
		{errors.New("random"), false},
	}

	for _, tt := range tests {
		reason := SkipReason(tt.err)
		if tt.wantNon && reason == "" {
			t.Errorf("SkipReason(%v) returned empty, expected a reason", tt.err)
		}
		if !tt.wantNon && reason != "" {
			t.Errorf("SkipReason(%v) = %q, expected empty", tt.err, reason)
		}
	}
}
