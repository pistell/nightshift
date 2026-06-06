package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCheckMode(t *testing.T) {
	tests := []struct {
		name     string
		msg      string
		wantCode int
	}{
		{"compliant", "feat(agents): add model selection support\n", 0},
		{"needs normalization", "Feature: Add model selection.\n", 1},
		{"non-conventional", "update the readme\n", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			code := run([]string{"--check", "-"}, strings.NewReader(tt.msg), &out, &errBuf)
			if code != tt.wantCode {
				t.Fatalf("exit code = %d, want %d (stderr: %s)", code, tt.wantCode, errBuf.String())
			}
			if out.Len() != 0 {
				t.Fatalf("--check should not write to stdout, got %q", out.String())
			}
		})
	}
}

func TestRunWriteStdin(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"--write", "-"}, strings.NewReader("Fix: Bug.\n"), &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got, want := out.String(), "fix: bug\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestRunWriteFileInPlace(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "COMMIT_EDITMSG")
	if err := os.WriteFile(path, []byte("Feature(API): Add retries.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := run([]string{"--write", path}, strings.NewReader(""), &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "feat(api): add retries\n"; string(got) != want {
		t.Fatalf("file = %q, want %q", got, want)
	}
	if out.Len() != 0 {
		t.Fatalf("--write to file should not touch stdout, got %q", out.String())
	}
}

func TestRunWriteBlocksUnfixable(t *testing.T) {
	// --write returns non-zero only when the message is still non-compliant
	// after normalization; successful auto-fixes (e.g. coercion) still pass.
	tests := []struct {
		name     string
		msg      string
		wantCode int
	}{
		{"empty subject is unfixable", "feat:\n", 1},
		{"unknown type is unfixable", "wibble: do a thing\n", 1},
		{"coercion is an auto-fix", "update the readme\n", 0},
		{"already compliant", "feat: add a thing\n", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			code := run([]string{"--write", "-"}, strings.NewReader(tt.msg), &out, &errBuf)
			if code != tt.wantCode {
				t.Fatalf("exit code = %d, want %d (stderr: %s)", code, tt.wantCode, errBuf.String())
			}
		})
	}
}

func TestRunMutuallyExclusiveFlags(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"--check", "--write", "-"}, strings.NewReader("feat: x\n"), &out, &errBuf)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}

func TestRunUnknownFlag(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"--bogus"}, strings.NewReader(""), &out, &errBuf)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}

func TestRunDefaultPreview(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"-"}, strings.NewReader("Fix: Bug.\n"), &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got, want := out.String(), "fix: bug\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}
