package syserr

import (
	"errors"
	"fmt"
	"syscall"
)

// Classify wraps a syscall error with a human-readable message.
// If the error is not a recognized syscall error, it is returned unchanged.
func Classify(err error) error {
	if err == nil {
		return nil
	}

	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return err
	}

	switch errno {
	case syscall.ENOSPC:
		return fmt.Errorf("disk full (ENOSPC): %w", err)
	case syscall.ENAMETOOLONG:
		return fmt.Errorf("filename too long (ENAMETOOLONG): %w", err)
	case syscall.EXDEV:
		return fmt.Errorf("cross-device rename not supported (EXDEV): %w", err)
	case syscall.EMFILE:
		return fmt.Errorf("too many open files (EMFILE) — try reducing -j workers: %w", err)
	case syscall.EIO:
		return fmt.Errorf("I/O error (EIO) — check network mount: %w", err)
	case syscall.EACCES:
		return fmt.Errorf("permission denied (EACCES): %w", err)
	case syscall.EROFS:
		return fmt.Errorf("read-only filesystem (EROFS): %w", err)
	default:
		return err
	}
}

// Wrap wraps an error with context and classifies any syscall errors within.
func Wrap(context string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", context, Classify(err))
}
