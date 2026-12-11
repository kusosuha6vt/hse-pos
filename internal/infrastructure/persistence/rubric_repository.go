package persistence

import "pos/internal/domain"

// InMemoryRubricRepository is a secondary adapter storing the course's single Rubric aggregate in memory.
type InMemoryRubricRepository struct {
	rubric *domain.Rubric
}

// NewInMemoryRubricRepository creates an in-memory rubric repository initialized with an empty Rubric.
func NewInMemoryRubricRepository() *InMemoryRubricRepository {
	return &InMemoryRubricRepository{
		rubric: domain.NewRubric(),
	}
}

// Get returns a defensive clone of the stored Rubric.
func (r *InMemoryRubricRepository) Get() *domain.Rubric {
	return r.rubric.Clone()
}

// Save replaces the stored Rubric with a defensive clone of the updated aggregate.
func (r *InMemoryRubricRepository) Save(rubric *domain.Rubric) {
	if rubric == nil {
		return
	}
	r.rubric = rubric.Clone()
}
