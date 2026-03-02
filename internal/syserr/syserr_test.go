package syserr

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"testing"
)

func TestClassifySyscallErrors(t *testing.T) {
	tests := []struct {
		errno    syscall.Errno
		contains string
	}{
		{syscall.ENOSPC, "disk full"},
		{syscall.ENAMETOOLONG, "filename too long"},
		{syscall.EXDEV, "cross-device rename"},
		{syscall.EMFILE, "too many open files"},
		{syscall.EIO, "I/O error"},
		{syscall.EACCES, "permission denied"},
		{syscall.EROFS, "read-only filesystem"},
	}

	for _, tt := range tests {
		t.Run(tt.contains, func(t *testing.T) {
			err := Classify(tt.errno)
			if err == nil {
				t.Fatal("expected non-nil error")
			}
			if !strings.Contains(err.Error(), tt.contains) {
				t.Errorf("Classify(%v) = %q, want to contain %q", tt.errno, err.Error(), tt.contains)
			}
			// Verify the original errno is still unwrappable
			var errno syscall.Errno
			if !errors.As(err, &errno) {
				t.Error("classified error should still unwrap to syscall.Errno")
			}
		})
	}
}

func TestClassifyNil(t *testing.T) {
	if err := Classify(nil); err != nil {
		t.Errorf("Classify(nil) = %v, want nil", err)
	}
}

func TestClassifyNonSyscallError(t *testing.T) {
	original := errors.New("some random error")
	result := Classify(original)
	if result != original {
		t.Errorf("Classify(non-syscall) should return error unchanged")
	}
}

func TestClassifyUnknownErrno(t *testing.T) {
	// Use an obscure errno that we don't classify
	result := Classify(syscall.ENOTEMPTY)
	// Should return unchanged
	var errno syscall.Errno
	if !errors.As(result, &errno) || errno != syscall.ENOTEMPTY {
		t.Errorf("unknown errno should pass through unchanged")
	}
}

func TestClassifyWrappedSyscallError(t *testing.T) {
	// Syscall errors are often wrapped by os package
	wrapped := fmt.Errorf("open /foo: %w", syscall.ENOSPC)
	result := Classify(wrapped)
	if !strings.Contains(result.Error(), "disk full") {
		t.Errorf("Classify(wrapped ENOSPC) = %q, want to contain 'disk full'", result.Error())
	}
}

func TestWrap(t *testing.T) {
	err := Wrap("write cbz", syscall.ENOSPC)
	if !strings.Contains(err.Error(), "write cbz") {
		t.Errorf("Wrap missing context: %q", err.Error())
	}
	if !strings.Contains(err.Error(), "disk full") {
		t.Errorf("Wrap missing classification: %q", err.Error())
	}
}

func TestWrapNil(t *testing.T) {
	if err := Wrap("context", nil); err != nil {
		t.Errorf("Wrap(nil) = %v, want nil", err)
	}
}

func TestWrapNonSyscall(t *testing.T) {
	original := errors.New("generic error")
	err := Wrap("context", original)
	if !strings.Contains(err.Error(), "context") {
		t.Errorf("Wrap missing context: %q", err.Error())
	}
	if !strings.Contains(err.Error(), "generic error") {
		t.Errorf("Wrap missing original: %q", err.Error())
	}
}
