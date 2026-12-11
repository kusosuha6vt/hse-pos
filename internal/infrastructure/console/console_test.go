package console_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/internal/application"
	"pos/internal/domain"
	"pos/internal/infrastructure/console"
	"pos/internal/infrastructure/export"
	"pos/internal/infrastructure/persistence"
)

func newTestApp(t *testing.T, input string, exportDir string) (*console.App, *bytes.Buffer) {
	t.Helper()
	csvExp, _ := export.NewFileResultExporter(export.NewCSVFormat())
	jsonExp, _ := export.NewFileResultExporter(export.NewJSONFormat())
	clock := func() time.Time { return time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC) }

	facade, err := application.NewGradingFacade(
		persistence.NewInMemoryStudentRepository(),
		persistence.NewInMemoryRubricRepository(),
		persistence.NewInMemoryEvaluationRepository(),
		domain.NewEvaluationFactory(clock),
		domain.NewFinalGradeCalculator(),
		[]domain.GradingStrategy{
			domain.NewWeightedSumStrategy(),
			domain.NewCompletedCriteriaStrategy(),
		},
		[]application.ResultExporter{csvExp, jsonExp},
	)
	if err != nil {
		t.Fatalf("failed to create facade: %v", err)
	}

	var out bytes.Buffer
	app, err := console.NewApp(facade, strings.NewReader(input), &out, exportDir)
	if err != nil {
		t.Fatalf("failed to create console app: %v", err)
	}
	return app, &out
}

func TestConsoleInteractiveFullWorkflow(t *testing.T) {
	exportDir := t.TempDir()
	script := strings.Join([]string{
		"1", "Ivan Petrov", "BSE245", // Add student #1
		"2",                      // Show students
		"4", "Exam", "10", "0,5", // Add criterion #1 (comma decimal!)
		"4", "Homework", "10", "0.5", // Add criterion #2
		"5",                          // Show rubric
		"7", "1", "1", "7,6", "good", // Evaluate student #1 on Exam: 7.6/10 -> 3.80
		"7", "1", "1", "12", "", // Duplicate evaluation rejected
		"7", "1", "2", "12", "", // Out-of-range 12/10 rejected
		"8",       // Show evaluations
		"11",      // Show final grades (3.80 -> 4)
		"13",      // Toggle HSE strict rounding ON (3.80 -> 3)
		"11",      // Show final grades (3.80 -> 3)
		"12", "2", // Switch to CompletedCriteria strategy (7.60 -> 8)
		"11",                      // Show final grades (7.60 -> 8)
		"9", "1", "9", "appealed", // Correct evaluation #1 -> 9.0
		"14", "csv", "report.csv", // Export CSV
		"14", "json", "../bad.json", // Reject path traversal
		"14", "json", "", // Export JSON with default filename
		"10", "1", // Cancel evaluation #1
		"6", "1", // Remove criterion #1
		"3", "1", // Remove student #1
		"99",       // Unknown command
		"7", "abc", // Non-integer error
		"0", // Exit
	}, "\n") + "\n"

	app, out := newTestApp(t, script, exportDir)
	if err := app.Run(); err != nil {
		t.Fatalf("Run returned unexpected error: %v", err)
	}

	text := out.String()
	expectedSnippets := []string{
		"Student added with id #1",
		"Criterion added with id #1",
		"Evaluation saved with id #1",
		"Error: student 1 already has evaluation 1",
		"Error: score 12.00 must be in range [0, 10.00]",
		"#1 Ivan Petrov (BSE245): 3.80 -> 4",
		"#1 Ivan Petrov (BSE245): 3.80 -> 3",
		"#1 Ivan Petrov (BSE245): 7.60 -> 8",
		"Evaluation corrected.",
		"Error: file name must not contain directory separators",
		"Evaluation canceled.",
		"Criterion removed.",
		"Student and all of their evaluations removed.",
		"Unknown command.",
		"Error: an integer was expected",
		"Goodbye!",
	}
	for _, snippet := range expectedSnippets {
		if !strings.Contains(text, snippet) {
			t.Errorf("expected output to contain %q\n--- full output ---\n%s", snippet, text)
		}
	}

	if _, err := os.Stat(filepath.Join(exportDir, "report.csv")); err != nil {
		t.Fatalf("expected exported report.csv to exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(exportDir, "grades.json")); err != nil {
		t.Fatalf("expected exported grades.json to exist: %v", err)
	}
}

func TestConsoleDemoScenarioAndEOF(t *testing.T) {
	exportDir := t.TempDir()
	app, out := newTestApp(t, "", exportDir)

	if err := app.RunDemo(); err != nil {
		t.Fatalf("RunDemo failed: %v", err)
	}

	text := out.String()
	for _, snippet := range []string{
		"=== 1. Students and Rubric ===",
		"[REJECTED] score 12 out of 10",
		"[REJECTED] criterion #99 not in rubric",
		"#3 Oleg Kuznetsov (BSE246): 3.80 -> 4",
		"#3 Oleg Kuznetsov (BSE246): 3.80 -> 3",
		"#3 Oleg Kuznetsov (BSE246): 6.33 -> 6",
		"Exported CSV",
		"Exported JSON",
	} {
		if !strings.Contains(text, snippet) {
			t.Errorf("expected demo output to contain %q", snippet)
		}
	}

	// Second demo call on non-empty state should notify cleanly instead of duplicating data
	if err := app.RunDemo(); err != nil {
		t.Fatalf("second RunDemo failed: %v", err)
	}
	if !strings.Contains(out.String(), "Demo requires an empty workspace") {
		t.Fatalf("expected non-empty demo guard message")
	}

	// EOF during interactive prompt exits cleanly without error
	eofApp, _ := newTestApp(t, "1\nIvan\n", exportDir)
	if err := eofApp.Run(); err != nil {
		t.Fatalf("expected clean EOF exit, got %v", err)
	}
}
