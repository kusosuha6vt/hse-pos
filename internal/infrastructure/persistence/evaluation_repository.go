package persistence

import "pos/internal/domain"

// InMemoryEvaluationRepository is a secondary adapter implementing domain.EvaluationRepository in memory.
type InMemoryEvaluationRepository struct {
	order       []domain.EvaluationID
	evaluations map[domain.EvaluationID]*domain.Evaluation
	lastID      domain.EvaluationID
}

// NewInMemoryEvaluationRepository creates an empty in-memory evaluation repository.
func NewInMemoryEvaluationRepository() *InMemoryEvaluationRepository {
	return &InMemoryEvaluationRepository{
		evaluations: make(map[domain.EvaluationID]*domain.Evaluation),
	}
}

// NextID generates the next sequential EvaluationID.
func (r *InMemoryEvaluationRepository) NextID() domain.EvaluationID {
	r.lastID++
	return r.lastID
}

// Save stores a defensive clone of the evaluation, preserving insertion order.
func (r *InMemoryEvaluationRepository) Save(evaluation *domain.Evaluation) {
	if evaluation == nil {
		return
	}
	if _, exists := r.evaluations[evaluation.ID()]; !exists {
		r.order = append(r.order, evaluation.ID())
	}
	r.evaluations[evaluation.ID()] = evaluation.Clone()
}

// FindByID returns a defensive clone of the evaluation with the given ID, if present.
func (r *InMemoryEvaluationRepository) FindByID(id domain.EvaluationID) (*domain.Evaluation, bool) {
	eval, ok := r.evaluations[id]
	if !ok {
		return nil, false
	}
	return eval.Clone(), true
}

// FindByStudent returns copies of all evaluations belonging to the given student in insertion order.
func (r *InMemoryEvaluationRepository) FindByStudent(studentID domain.StudentID) []*domain.Evaluation {
	var result []*domain.Evaluation
	for _, id := range r.order {
		if eval, ok := r.evaluations[id]; ok && eval.StudentID() == studentID {
			result = append(result, eval.Clone())
		}
	}
	return result
}

// FindAll returns copies of all evaluations in insertion order.
func (r *InMemoryEvaluationRepository) FindAll() []*domain.Evaluation {
	result := make([]*domain.Evaluation, 0, len(r.order))
	for _, id := range r.order {
		if eval, ok := r.evaluations[id]; ok {
			result = append(result, eval.Clone())
		}
	}
	return result
}

// Delete removes an evaluation by ID if present.
func (r *InMemoryEvaluationRepository) Delete(id domain.EvaluationID) {
	if _, exists := r.evaluations[id]; !exists {
		return
	}
	delete(r.evaluations, id)
	for i, existingID := range r.order {
		if existingID == id {
			r.order = append(r.order[:i], r.order[i+1:]...)
			break
		}
	}
}
