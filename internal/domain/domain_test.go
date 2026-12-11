package domain_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"pos/internal/domain"
)

func fixedClock(year int, month time.Month, day int) domain.Clock {
	ts := time.Date(year, month, day, 12, 0, 0, 0, time.UTC)
	return func() time.Time { return ts }
}

func TestScoreValueObject(t *testing.T) {
	t.Run("valid boundaries and equality by value", func(t *testing.T) {
		s1, err := domain.NewScore(8, 10)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		s2, err := domain.NewScore(8, 10)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if s1 != s2 {
			t.Fatalf("expected value equality for Score, got %v != %v", s1, s2)
		}
		if math.Abs(s1.Ratio()-0.8) > 1e-9 {
			t.Fatalf("expected ratio 0.8, got %v", s1.Ratio())
		}
		if !s1.IsValid() {
			t.Fatalf("expected Score to be valid")
		}

		zero, err := domain.NewScore(math.Copysign(0, -1), 10)
		if err != nil {
			t.Fatalf("unexpected error for zero: %v", err)
		}
		if math.Signbit(zero.Value()) {
			t.Fatalf("expected -0.0 to be normalized to +0.0")
		}
		full, err := domain.NewScore(10, 10)
		if err != nil || full.Ratio() != 1.0 {
			t.Fatalf("expected full score ratio 1.0, got %v (err=%v)", full.Ratio(), err)
		}
	})

	t.Run("zero value score is invalid", func(t *testing.T) {
		var zero domain.Score
		if zero.IsValid() {
			t.Fatalf("zero-value Score should report IsValid() == false")
		}
		if zero.Ratio() != 0 {
			t.Fatalf("zero-value Score.Ratio() should be 0")
		}
	})

	t.Run("invalid bounds and non-finite numbers", func(t *testing.T) {
		cases := []struct {
			name     string
			value    float64
			maxScore float64
		}{
			{"negative score", -0.1, 10},
			{"exceeds max score", 12, 10},
			{"NaN score", math.NaN(), 10},
			{"Inf score", math.Inf(1), 10},
			{"zero max score", 0, 0},
			{"negative max score", 0, -5},
			{"NaN max score", 5, math.NaN()},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := domain.NewScore(tc.value, tc.maxScore)
				if !errors.Is(err, domain.ErrValidation) {
					t.Fatalf("expected ErrValidation, got %v", err)
				}
			})
		}
	})
}

func TestWeightValueObject(t *testing.T) {
	w, err := domain.NewWeight(0.25)
	if err != nil || w.Value() != 0.25 {
		t.Fatalf("expected valid weight 0.25, got %v (err=%v)", w.Value(), err)
	}
	if _, err := domain.NewWeight(1.0); err != nil {
		t.Fatalf("weight 1.0 should be valid, got %v", err)
	}

	for _, invalid := range []float64{0, -0.2, 1.01, math.NaN(), math.Inf(1)} {
		if _, err := domain.NewWeight(invalid); !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("expected ErrValidation for weight %v, got %v", invalid, err)
		}
	}
}

func TestFinalGradeValueObject(t *testing.T) {
	g1, err := domain.NewFinalGrade(5.5)
	if err != nil || g1.Rounded() != 6 {
		t.Fatalf("expected 5.5 -> 6, got %.2f -> %d (err=%v)", g1.Value(), g1.Rounded(), err)
	}
	g2, err := domain.NewFinalGrade(5.49)
	if err != nil || g2.Rounded() != 5 {
		t.Fatalf("expected 5.49 -> 5, got %.2f -> %d (err=%v)", g2.Value(), g2.Rounded(), err)
	}

	// Immutability of WithRounded
	modified, err := g1.WithRounded(5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if g1.Rounded() != 6 || modified.Rounded() != 5 || modified.Value() != g1.Value() {
		t.Fatalf("WithRounded should return a new immutable copy")
	}
	if _, err := g1.WithRounded(11); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for rounded=11, got %v", err)
	}

	for _, invalid := range []float64{-0.1, 10.1, math.NaN(), math.Inf(-1)} {
		if _, err := domain.NewFinalGrade(invalid); !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("expected ErrValidation for grade %v, got %v", invalid, err)
		}
	}
}

func TestStudentEntity(t *testing.T) {
	s1, err := domain.NewStudent(1, "  Ivan Petrov  ", " BSE245 ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s1.FullName() != "Ivan Petrov" || s1.Group() != "BSE245" {
		t.Fatalf("expected trimmed fields, got %q / %q", s1.FullName(), s1.Group())
	}

	s2, _ := domain.NewStudent(1, "Different Name", "BSE246")
	s3, _ := domain.NewStudent(2, "Ivan Petrov", "BSE245")
	if !s1.SameIdentity(s2) {
		t.Fatalf("entities with same ID should match identity")
	}
	if s1.SameIdentity(s3) {
		t.Fatalf("entities with different IDs must not match identity")
	}

	cases := []struct {
		id    domain.StudentID
		name  string
		group string
	}{
		{0, "Ivan", "BSE245"},
		{-1, "Ivan", "BSE245"},
		{1, "   ", "BSE245"},
		{1, "Ivan", ""},
	}
	for _, tc := range cases {
		if _, err := domain.NewStudent(tc.id, tc.name, tc.group); !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("expected ErrValidation for %+v, got %v", tc, err)
		}
	}
}

func TestRubricAggregateInvariants(t *testing.T) {
	rubric := domain.NewRubric()

	c1, err := rubric.AddCriterion("Exam", 10, 0.3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	c2, err := rubric.AddCriterion("Homework", 20, 0.7)
	if err != nil {
		t.Fatalf("unexpected error for sum=1.0: %v", err)
	}
	if math.Abs(rubric.TotalWeight()-1.0) > 1e-9 {
		t.Fatalf("expected total weight 1.0, got %v", rubric.TotalWeight())
	}

	// Adding beyond total weight 1.0 must fail without mutating rubric
	if _, err := rubric.AddCriterion("Extra", 10, 0.1); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation when exceeding total weight, got %v", err)
	}
	if len(rubric.Criteria()) != 2 {
		t.Fatalf("failed AddCriterion mutated rubric")
	}

	// Duplicate criterion name (case-insensitive) must fail
	r2 := domain.NewRubric()
	_, _ = r2.AddCriterion("Seminars", 10, 0.3)
	if _, err := r2.AddCriterion("seminars", 5, 0.2); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for duplicate criterion name, got %v", err)
	}

	// Invalid maxScore or blank name must fail
	if _, err := r2.AddCriterion("", 10, 0.2); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for blank name")
	}
	if _, err := r2.AddCriterion("Lab", 0, 0.2); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for non-positive maxScore")
	}

	// Lookup and removal
	if !rubric.Contains(c1.ID()) || !rubric.Contains(c2.ID()) {
		t.Fatalf("rubric should contain added criteria")
	}
	if _, err := rubric.Criterion(99); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for unknown criterion")
	}
	if err := rubric.RemoveCriterion(c1.ID()); err != nil {
		t.Fatalf("unexpected error removing criterion: %v", err)
	}
	if rubric.Contains(c1.ID()) {
		t.Fatalf("removed criterion still present")
	}
	if err := rubric.RemoveCriterion(c1.ID()); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("removing absent criterion should fail")
	}

	// Defensive slice copy
	list := rubric.Criteria()
	list[0] = domain.Criterion{}
	if rubric.Criteria()[0].ID() != c2.ID() {
		t.Fatalf("mutating Criteria() slice corrupted internal rubric state")
	}
}

func TestEvaluationFactoryAndCorrection(t *testing.T) {
	rubric := domain.NewRubric()
	exam, _ := rubric.AddCriterion("Exam", 10, 0.6)
	hw, _ := rubric.AddCriterion("Homework", 5, 0.4)

	factory := domain.NewEvaluationFactory(fixedClock(2026, time.May, 15))

	eval, err := factory.Create(1, 10, rubric, exam.ID(), 8.5, "  solid answer  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if eval.Score().Value() != 8.5 || eval.Score().MaxScore() != 10 {
		t.Fatalf("unexpected score: %+v", eval.Score())
	}
	if eval.Comment() != "solid answer" {
		t.Fatalf("expected trimmed comment, got %q", eval.Comment())
	}
	if eval.EvaluatedAt().Format("2006-01-02") != "2026-05-15" {
		t.Fatalf("expected deterministic date from clock, got %v", eval.EvaluatedAt())
	}

	// Reject 12 out of 10
	if _, err := factory.Create(2, 10, rubric, exam.ID(), 12, ""); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for score 12/10, got %v", err)
	}
	// Reject criterion not in rubric
	if _, err := factory.Create(3, 10, rubric, domain.CriterionID(99), 5, ""); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for missing criterion, got %v", err)
	}

	// Correction preserves entity identity and re-validates bounds
	originalID := eval.ID()
	if err := eval.Correct(exam, 9.5, "updated"); err != nil {
		t.Fatalf("unexpected error on correction: %v", err)
	}
	if eval.ID() != originalID || eval.Score().Value() != 9.5 || eval.Comment() != "updated" {
		t.Fatalf("unexpected state after correction")
	}

	// Correction rejects out-of-range score without mutating previous score
	if err := eval.Correct(exam, 11, "too high"); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation on out-of-range correction, got %v", err)
	}
	if eval.Score().Value() != 9.5 {
		t.Fatalf("failed correction mutated score")
	}

	// Correction rejects wrong criterion
	if err := eval.Correct(hw, 4, "wrong criterion"); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation when correcting with different criterion, got %v", err)
	}
}

func TestStrategiesDecoratorAndCalculator(t *testing.T) {
	rubric := domain.NewRubric()
	c1, _ := rubric.AddCriterion("Lectures", 10, 0.2)
	c2, _ := rubric.AddCriterion("Deadlines", 5, 0.2)
	c3, _ := rubric.AddCriterion("Seminars", 10, 0.2)
	_, _ = rubric.AddCriterion("Exam", 10, 0.4)

	student, _ := domain.NewStudent(1, "Oleg", "BSE246")
	otherStudent, _ := domain.NewStudent(2, "Anna", "BSE245")
	factory := domain.NewEvaluationFactory(fixedClock(2026, time.May, 15))

	e1, _ := factory.Create(1, student.ID(), rubric, c1.ID(), 6, "") // 0.2 * 0.6 = 0.12
	e2, _ := factory.Create(2, student.ID(), rubric, c2.ID(), 3, "") // 0.2 * 0.6 = 0.12
	e3, _ := factory.Create(3, student.ID(), rubric, c3.ID(), 7, "") // 0.2 * 0.7 = 0.14 -> sum = 0.38 -> 3.80

	calc := domain.NewFinalGradeCalculator()
	weighted := domain.NewWeightedSumStrategy()
	completed := domain.NewCompletedCriteriaStrategy()

	// Weighted sum: 3.80 -> standard rounding 4
	gWeighted, err := calc.Calculate(student, rubric, []*domain.Evaluation{e1, e2, e3}, weighted)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(gWeighted.Value()-3.80) > 1e-9 || gWeighted.Rounded() != 4 {
		t.Fatalf("expected 3.80 -> 4, got %.2f -> %d", gWeighted.Value(), gWeighted.Rounded())
	}

	// Decorator over WeightedSum: 3.80 -> HSE strict rounding 3 (< 4 floors down)
	hseWeighted, err := domain.NewHSERoundingDecorator(weighted)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	gHSE, err := calc.Calculate(student, rubric, []*domain.Evaluation{e1, e2, e3}, hseWeighted)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(gHSE.Value()-3.80) > 1e-9 || gHSE.Rounded() != 3 {
		t.Fatalf("expected HSE rounding 3.80 -> 3, got %.2f -> %d", gHSE.Value(), gHSE.Rounded())
	}

	// Completed criteria: 0.38 / 0.60 * 10 = 6.333... -> 6
	gCompleted, err := calc.Calculate(student, rubric, []*domain.Evaluation{e1, e2, e3}, completed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(gCompleted.Value()-(3.80/0.60)) > 1e-9 || gCompleted.Rounded() != 6 {
		t.Fatalf("expected 6.33 -> 6, got %.2f -> %d", gCompleted.Value(), gCompleted.Rounded())
	}

	// Decorator over CompletedCriteria (>= 4.0 keeps standard arithmetic rounding)
	hseCompleted, _ := domain.NewHSERoundingDecorator(completed)
	gHSECompleted, err := calc.Calculate(student, rubric, []*domain.Evaluation{e1, e2, e3}, hseCompleted)
	if err != nil || gHSECompleted.Rounded() != 6 {
		t.Fatalf("grades >= 4 should not floor down, got %.2f -> %d (err=%v)", gHSECompleted.Value(), gHSECompleted.Rounded(), err)
	}

	// Empty evaluations give 0 in both strategies
	gEmpty, err := calc.Calculate(student, rubric, nil, completed)
	if err != nil || gEmpty.Value() != 0 || gEmpty.Rounded() != 0 {
		t.Fatalf("expected 0 for empty evaluations, got %+v (err=%v)", gEmpty, err)
	}

	// Consistency checks in Domain Service
	foreignEval, _ := factory.Create(4, otherStudent.ID(), rubric, c1.ID(), 9, "")
	if _, err := calc.Calculate(student, rubric, []*domain.Evaluation{foreignEval}, weighted); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for foreign student's evaluation, got %v", err)
	}

	dupEval, _ := factory.Create(5, student.ID(), rubric, c1.ID(), 8, "")
	if _, err := calc.Calculate(student, rubric, []*domain.Evaluation{e1, dupEval}, weighted); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for duplicate criterion evaluation, got %v", err)
	}

	removedRubric := rubric.Clone()
	_ = removedRubric.RemoveCriterion(c1.ID())
	if _, err := calc.Calculate(student, removedRubric, []*domain.Evaluation{e1}, weighted); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for criterion absent from rubric, got %v", err)
	}

	if _, err := domain.NewHSERoundingDecorator(nil); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for nil inner strategy")
	}
}
