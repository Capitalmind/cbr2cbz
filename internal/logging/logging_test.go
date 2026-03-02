package logging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cbr2cbz/internal/types"
)

func TestWriteFailureLogWithErrors(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "failures.log")

	batch := &types.BatchResult{
		Results: []types.FileResult{
			{Path: "/comics/good.cbr", Result: types.OK},
			{Path: "/comics/bad.cbr", Result: types.ERROR, Message: "corrupt archive"},
			{Path: "/comics/partial.cbr", Result: types.PARTIAL, Output: "/comics/partial.cbz", Message: "3 files extracted"},
			{Path: "/comics/renamed.cbr", Result: types.RENAMED},
		},
	}

	if err := WriteFailureLog(logPath, batch); err != nil {
		t.Fatalf("WriteFailureLog: %v", err)
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	content := string(data)

	if !strings.Contains(content, "[ERROR]") {
		t.Error("log missing [ERROR] entry")
	}
	if !strings.Contains(content, "bad.cbr") {
		t.Error("log missing bad.cbr path")
	}
	if !strings.Contains(content, "corrupt archive") {
		t.Error("log missing error reason")
	}
	if !strings.Contains(content, "[PARTIAL]") {
		t.Error("log missing [PARTIAL] entry")
	}
	if !strings.Contains(content, "partial.cbr") {
		t.Error("log missing partial.cbr path")
	}

	// Should NOT contain OK or RENAMED entries
	if strings.Contains(content, "good.cbr") {
		t.Error("log should not contain OK entries")
	}
	if strings.Contains(content, "renamed.cbr") {
		t.Error("log should not contain RENAMED entries")
	}
}

func TestWriteFailureLogNoErrors(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "failures.log")

	batch := &types.BatchResult{
		Results: []types.FileResult{
			{Path: "/comics/good.cbr", Result: types.OK},
			{Path: "/comics/renamed.cbr", Result: types.RENAMED},
		},
	}

	if err := WriteFailureLog(logPath, batch); err != nil {
		t.Fatalf("WriteFailureLog: %v", err)
	}

	// File should not be created when there are no failures
	if _, err := os.Stat(logPath); err == nil {
		t.Error("log file should not be created when no failures")
	}
}
