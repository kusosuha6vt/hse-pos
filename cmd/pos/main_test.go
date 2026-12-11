package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestMainRunFlags(t *testing.T) {
	t.Run("demo exits zero", func(t *testing.T) {
		var out, errOut bytes.Buffer
		code := run([]string{"--demo", "--export-dir", t.TempDir()}, strings.NewReader(""), &out, &errOut)
		if code != exitSuccess {
			t.Fatalf("expected exit 0, got %d (stderr=%s)", code, errOut.String())
		}
		if !strings.Contains(out.String(), "=== 6. Exporting Final Grades") {
			t.Fatalf("expected demo output")
		}
	})

	t.Run("help exits zero", func(t *testing.T) {
		var out, errOut bytes.Buffer
		code := run([]string{"--help"}, strings.NewReader(""), &out, &errOut)
		if code != exitSuccess {
			t.Fatalf("expected exit 0 for --help, got %d", code)
		}
	})

	t.Run("unknown flag exits usage error", func(t *testing.T) {
		var out, errOut bytes.Buffer
		code := run([]string{"--unknown"}, strings.NewReader(""), &out, &errOut)
		if code != exitUsageError {
			t.Fatalf("expected exit %d, got %d", exitUsageError, code)
		}
	})

	t.Run("unexpected positional argument exits usage error", func(t *testing.T) {
		var out, errOut bytes.Buffer
		code := run([]string{"extra"}, strings.NewReader(""), &out, &errOut)
		if code != exitUsageError {
			t.Fatalf("expected exit %d, got %d", exitUsageError, code)
		}
	})
}
