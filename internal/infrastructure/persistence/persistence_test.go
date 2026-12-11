package persistence_test

import (
	"testing"
	"time"

	"pos/internal/domain"
	"pos/internal/infrastructure/persistence"
)

func TestInMemoryRepositoriesPreserveOrderAndIsolation(t *testing.T) {
	students := persistence.NewInMemoryStudentRepository()
	s1, _ := domain.NewStudent(students.NextID(), "Alice", "BSE241")
	s2, _ := domain.NewStudent(students.NextID(), "Bob", "BSE242")
	students.Save(s1)
	students.Save(s2)

	all := students.FindAll()
	if len(all) != 2 || all[0].ID() != s1.ID() || all[1].ID() != s2.ID() {
		t.Fatalf("expected insertion order [1, 2], got %+v", all)
	}

	students.Delete(s1.ID())
	if _, ok := students.FindByID(s1.ID()); ok {
		t.Fatalf("deleted student should not be found")
	}

	// Rubric defensive clone isolation: mutating fetched rubric without Save must not affect stored state.
	rubrics := persistence.NewInMemoryRubricRepository()
	r := rubrics.Get()
	c1, _ := r.AddCriterion("Exam", 10, 0.5)
	rubrics.Save(r)

	fetched := rubrics.Get()
	_, _ = fetched.AddCriterion("Unsaved", 10, 0.5)
	if len(rubrics.Get().Criteria()) != 1 {
		t.Fatalf("mutating fetched rubric without Save leaked into repository")
	}

	// Evaluation defensive clone isolation
	evals := persistence.NewInMemoryEvaluationRepository()
	factory := domain.NewEvaluationFactory(func() time.Time { return time.Unix(0, 0).UTC() })
	e1, _ := factory.Create(evals.NextID(), s2.ID(), rubrics.Get(), c1.ID(), 7, "ok")
	evals.Save(e1)

	loaded, ok := evals.FindByID(e1.ID())
	if !ok {
		t.Fatalf("expected saved evaluation to exist")
	}
	_ = loaded.Correct(c1, 10, "mutated without save")

	reloaded, _ := evals.FindByID(e1.ID())
	if reloaded.Score().Value() != 7 {
		t.Fatalf("mutating returned evaluation without Save corrupted repository state")
	}

	if got := evals.FindByStudent(s2.ID()); len(got) != 1 {
		t.Fatalf("expected 1 evaluation for student, got %d", len(got))
	}
	evals.Delete(e1.ID())
	if len(evals.FindAll()) != 0 {
		t.Fatalf("expected empty evaluation repository after Delete")
	}
}
