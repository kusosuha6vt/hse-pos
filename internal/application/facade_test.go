package application_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"pos/internal/application"
	"pos/internal/domain"
	"pos/internal/infrastructure/persistence"
)

type spyExporter struct {
	format      string
	lastPath    string
	lastResults []application.StudentResult
}

func (s *spyExporter) Format() string { return s.format }

func (s *spyExporter) Export(results []application.StudentResult, targetPath string) (string, error) {
	s.lastPath = targetPath
	s.lastResults = append([]application.StudentResult(nil), results...)
	return targetPath, nil
}

func newTestFacade(t *testing.T, exporters ...application.ResultExporter) *application.GradingFacade {
	t.Helper()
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
		exporters,
	)
	if err != nil {
		t.Fatalf("failed to build facade: %v", err)
	}
	return facade
}

func TestGradingFacadeEndToEndBehavior(t *testing.T) {
	exporter := &spyExporter{format: "csv"}
	facade := newTestFacade(t, exporter)

	student, err := facade.AddStudent("Ivan Petrov", "BSE245")
	if err != nil {
		t.Fatalf("AddStudent failed: %v", err)
	}
	exam, err := facade.AddCriterion("Exam", 10, 0.6)
	if err != nil {
		t.Fatalf("AddCriterion failed: %v", err)
	}
	hw, err := facade.AddCriterion("Homework", 10, 0.4)
	if err != nil {
		t.Fatalf("AddCriterion failed: %v", err)
	}

	// Score 6/10 on Exam (0.6 * 0.6 = 0.36 -> 3.60)
	eval1, err := facade.Evaluate(student.ID(), exam.ID(), 6, "first attempt")
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	// Duplicate evaluation for the same (student, criterion) must be rejected
	if _, err := facade.Evaluate(student.ID(), exam.ID(), 9, "dup"); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation on duplicate evaluation, got %v", err)
	}

	// Cannot delete criterion while evaluations reference it
	if err := facade.RemoveCriterion(exam.ID()); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation deleting evaluated criterion, got %v", err)
	}

	// Initial grade: 3.60 -> 4 (standard rounding)
	results, err := facade.Results()
	if err != nil || len(results) != 1 {
		t.Fatalf("unexpected results: %+v (err=%v)", results, err)
	}
	if math.Abs(results[0].Grade-3.60) > 1e-9 || results[0].RoundedGrade != 4 {
		t.Fatalf("expected 3.60 -> 4, got %.2f -> %d", results[0].Grade, results[0].RoundedGrade)
	}

	// Enable HSE strict rounding decorator: 3.60 -> 3
	facade.SetHSERounding(true)
	results, _ = facade.Results()
	if results[0].RoundedGrade != 3 {
		t.Fatalf("expected HSE rounding 3.60 -> 3, got %d", results[0].RoundedGrade)
	}

	// Switch strategy to CompletedCriteria: 6.00 -> 6 (unaffected by <4 floor)
	if err := facade.SelectStrategy(2); err != nil {
		t.Fatalf("SelectStrategy failed: %v", err)
	}
	results, _ = facade.Results()
	if math.Abs(results[0].Grade-6.0) > 1e-9 || results[0].RoundedGrade != 6 {
		t.Fatalf("expected 6.00 -> 6, got %.2f -> %d", results[0].Grade, results[0].RoundedGrade)
	}

	// Correcting evaluation immediately changes recalculated grade
	if err := facade.CorrectEvaluation(eval1.ID(), 9, "appealed"); err != nil {
		t.Fatalf("CorrectEvaluation failed: %v", err)
	}
	results, _ = facade.Results()
	if math.Abs(results[0].Grade-9.0) > 1e-9 {
		t.Fatalf("expected 9.00 after correction, got %.2f", results[0].Grade)
	}

	// Export via port
	written, err := facade.ExportResults("CSV", "results/out.csv")
	if err != nil {
		t.Fatalf("ExportResults failed: %v", err)
	}
	if written != "results/out.csv" || len(exporter.lastResults) != 1 {
		t.Fatalf("unexpected export invocation: path=%q results=%d", written, len(exporter.lastResults))
	}
	if _, err := facade.ExportResults("xml", "results/out.xml"); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for unknown export format, got %v", err)
	}

	// Canceling evaluation allows removing criterion and resets grade to 0
	if err := facade.CancelEvaluation(eval1.ID()); err != nil {
		t.Fatalf("CancelEvaluation failed: %v", err)
	}
	if err := facade.RemoveCriterion(exam.ID()); err != nil {
		t.Fatalf("RemoveCriterion should succeed after canceling evaluations: %v", err)
	}
	results, _ = facade.Results()
	if results[0].Grade != 0 {
		t.Fatalf("expected 0 grade after canceling all evaluations, got %.2f", results[0].Grade)
	}

	// Removing student cascades to their evaluations
	if _, err := facade.Evaluate(student.ID(), hw.ID(), 8, ""); err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}
	if err := facade.RemoveStudent(student.ID()); err != nil {
		t.Fatalf("RemoveStudent failed: %v", err)
	}
	if len(facade.Students()) != 0 || len(facade.Evaluations()) != 0 {
		t.Fatalf("expected cascading removal of student evaluations")
	}
}

func TestGradingFacadeValidationErrors(t *testing.T) {
	if _, err := application.NewGradingFacade(nil, nil, nil, nil, nil, nil, nil); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for nil dependencies")
	}

	facade := newTestFacade(t)
	if err := facade.SelectStrategy(99); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid strategy index")
	}
	if _, err := facade.Student(42); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for missing student")
	}
	if err := facade.CancelEvaluation(42); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for missing evaluation")
	}
}
