package main

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestRunMigratesSQLiteAndReportsEntityCount(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cli.db")
	var stdout, stderr bytes.Buffer
	code := run([]string{"labview", path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit code = %d, stderr = %s", code, stderr.String())
	}
	if got, want := stdout.String(), "entities: 0\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}
