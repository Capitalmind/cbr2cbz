package types

import "testing"

func TestResultString(t *testing.T) {
	tests := []struct {
		r    Result
		want string
	}{
		{OK, "OK"},
		{PARTIAL, "PARTIAL"},
		{ERROR, "ERROR"},
		{SKIPPED, "SKIPPED"},
		{RENAMED, "RENAMED"},
		{Result(99), "Result(99)"},
	}
	for _, tt := range tests {
		if got := tt.r.String(); got != tt.want {
			t.Errorf("Result(%d).String() = %q, want %q", int(tt.r), got, tt.want)
		}
	}
}

func TestArchiveTypeString(t *testing.T) {
	tests := []struct {
		a    ArchiveType
		want string
	}{
		{ArchiveRAR4, "RAR4"},
		{ArchiveRAR5, "RAR5"},
		{ArchiveZIP, "ZIP"},
		{ArchiveUnknown, "Unknown"},
	}
	for _, tt := range tests {
		if got := tt.a.String(); got != tt.want {
			t.Errorf("ArchiveType(%d).String() = %q, want %q", int(tt.a), got, tt.want)
		}
	}
}

func TestCountByResult(t *testing.T) {
	batch := &BatchResult{
		Results: []FileResult{
			{Result: OK},
			{Result: OK},
			{Result: PARTIAL},
			{Result: ERROR},
			{Result: SKIPPED},
			{Result: RENAMED},
			{Result: OK},
		},
	}

	if got := batch.CountByResult(OK); got != 3 {
		t.Errorf("CountByResult(OK) = %d, want 3", got)
	}
	if got := batch.CountByResult(PARTIAL); got != 1 {
		t.Errorf("CountByResult(PARTIAL) = %d, want 1", got)
	}
	if got := batch.CountByResult(ERROR); got != 1 {
		t.Errorf("CountByResult(ERROR) = %d, want 1", got)
	}
	if got := batch.Total(); got != 7 {
		t.Errorf("Total() = %d, want 7", got)
	}
	if !batch.HasErrors() {
		t.Error("HasErrors() = false, want true")
	}
}

func TestHasErrorsNoErrors(t *testing.T) {
	batch := &BatchResult{
		Results: []FileResult{
			{Result: OK},
			{Result: RENAMED},
			{Result: SKIPPED},
		},
	}
	if batch.HasErrors() {
		t.Error("HasErrors() = true, want false")
	}
}
