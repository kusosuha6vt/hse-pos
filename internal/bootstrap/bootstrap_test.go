package bootstrap

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/internal/application"
	"pos/internal/domain"
)

type fakeExporter struct {
	format  string
	called  int
	results []application.StudentResult
}

func (f *fakeExporter) Format() string { return f.format }

func (f *fakeExporter) Export(results []application.StudentResult, targetPath string) (string, error) {
	f.called++
	f.results = append([]application.StudentResult(nil), results...)
	return "fake://" + targetPath, nil
}

func TestBuildDefaultGraphAndRunDemo(t *testing.T) {
	exportDir := t.TempDir()
	var out bytes.Buffer

	app, err := Build(Options{
		Input:     strings.NewReader(""),
		Output:    &out,
		ExportDir: exportDir,
	})
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}
	if err := app.RunDemo(); err != nil {
		t.Fatalf("RunDemo failed: %v", err)
	}

	for _, name := range []string{"demo-grades.csv", "demo-grades.json"} {
		if _, err := os.Stat(filepath.Join(exportDir, name)); err != nil {
			t.Fatalf("expected exported file %s to exist: %v", name, err)
		}
	}
}

func TestDigContainerSupportsPortSubstitution(t *testing.T) {
	fakeCSV := &fakeExporter{format: "csv"}
	fakeJSON := &fakeExporter{format: "json"}
	fixedDate := time.Date(2030, time.January, 20, 0, 0, 0, 0, time.UTC)

	var out bytes.Buffer
	app, err := build(
		Options{
			Input:     strings.NewReader(""),
			Output:    &out,
			ExportDir: "virtual",
		},
		overrides{
			clockProvider: func() domain.Clock {
				return func() time.Time { return fixedDate }
			},
			exportersProvider: func() ([]application.ResultExporter, error) {
				return []application.ResultExporter{fakeCSV, fakeJSON}, nil
			},
		},
	)
	if err != nil {
		t.Fatalf("container build with overrides failed: %v", err)
	}
	if err := app.RunDemo(); err != nil {
		t.Fatalf("RunDemo failed: %v", err)
	}

	if !strings.Contains(out.String(), "2030-01-20") {
		t.Fatalf("expected substituted Clock date 2030-01-20 in output")
	}
	if fakeCSV.called != 1 || fakeJSON.called != 1 {
		t.Fatalf("expected both substituted exporters to be called once, got csv=%d json=%d", fakeCSV.called, fakeJSON.called)
	}
	if len(fakeCSV.results) != 3 {
		t.Fatalf("expected 3 exported student results, got %d", len(fakeCSV.results))
	}
}
