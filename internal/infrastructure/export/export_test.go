package export_test

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/internal/application"
	"pos/internal/infrastructure/export"
)

func sampleResults() []application.StudentResult {
	return []application.StudentResult{
		{
			StudentID:    1,
			FullName:     `Ivan "The Great", Petrov`,
			Group:        "BSE245",
			Grade:        9.10,
			RoundedGrade: 9,
			Rule:         "Weighted sum + HSE rounding (<4 floors down)",
		},
		{
			StudentID:    2,
			FullName:     "Oleg Kuznetsov",
			Group:        "BSE246",
			Grade:        3.80,
			RoundedGrade: 3,
			Rule:         "Weighted sum + HSE rounding (<4 floors down)",
		},
	}
}

func TestCSVExportAndEscaping(t *testing.T) {
	exporter, err := export.NewFileResultExporter(export.NewCSVFormat())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exporter.Format() != "csv" {
		t.Fatalf("expected format csv, got %q", exporter.Format())
	}

	target := filepath.Join(t.TempDir(), "nested", "grades.csv")
	writtenPath, err := exporter.Export(sampleResults(), target)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}
	if writtenPath != target {
		t.Fatalf("expected path %s, got %s", target, writtenPath)
	}

	f, err := os.Open(writtenPath)
	if err != nil {
		t.Fatalf("could not open exported CSV: %v", err)
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatalf("exported CSV is not valid RFC 4180: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("expected header + 2 rows, got %d", len(rows))
	}
	if rows[1][1] != `Ivan "The Great", Petrov` || rows[1][3] != "9.10" || rows[2][4] != "3" {
		t.Fatalf("unexpected CSV cells: %+v", rows)
	}
}

func TestJSONExportAndEscaping(t *testing.T) {
	exporter, err := export.NewFileResultExporter(export.NewJSONFormat())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	target := filepath.Join(t.TempDir(), "grades.json")
	writtenPath, err := exporter.Export(sampleResults(), target)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	raw, err := os.ReadFile(writtenPath)
	if err != nil {
		t.Fatalf("could not read exported JSON: %v", err)
	}
	if strings.Contains(string(raw), `\u003c`) {
		t.Fatalf("expected readable '<' without HTML escaping in JSON: %s", raw)
	}

	var decoded []application.StudentResult
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("exported JSON is invalid: %v\ncontent:\n%s", err, raw)
	}
	if len(decoded) != 2 || decoded[0].FullName != `Ivan "The Great", Petrov` || decoded[1].RoundedGrade != 3 {
		t.Fatalf("unexpected decoded JSON: %+v", decoded)
	}

	// Empty slice produces valid empty JSON array
	emptyPath := filepath.Join(t.TempDir(), "empty.json")
	if _, err := exporter.Export(nil, emptyPath); err != nil {
		t.Fatalf("empty JSON export failed: %v", err)
	}
	emptyRaw, _ := os.ReadFile(emptyPath)
	var emptyDecoded []application.StudentResult
	if err := json.Unmarshal(emptyRaw, &emptyDecoded); err != nil || len(emptyDecoded) != 0 {
		t.Fatalf("expected valid empty JSON array, got %q (err=%v)", emptyRaw, err)
	}
}

func TestExporterErrors(t *testing.T) {
	if _, err := export.NewFileResultExporter(nil); !errors.Is(err, application.ErrExport) {
		t.Fatalf("expected ErrExport for nil format, got %v", err)
	}

	exporter, _ := export.NewFileResultExporter(export.NewCSVFormat())
	if _, err := exporter.Export(nil, "   "); !errors.Is(err, application.ErrExport) {
		t.Fatalf("expected ErrExport for blank path, got %v", err)
	}

	// Trying to write onto an existing directory path must fail cleanly with ErrExport
	dirPath := t.TempDir()
	if _, err := exporter.Export(sampleResults(), dirPath); !errors.Is(err, application.ErrExport) {
		t.Fatalf("expected ErrExport when target is a directory, got %v", err)
	}
}
