package domain

import (
	"strings"
	"time"
)

// Clock supplies the current time without coupling domain objects to global system time.
type Clock func() time.Time

// EvaluationFactory (GoF Creational: Factory) is the single point for creating valid Evaluation entities.
// It guarantees that the criterion exists in the Rubric and that the Score respects that criterion's maxScore.
type EvaluationFactory struct {
	clock Clock
}

// NewEvaluationFactory constructs an EvaluationFactory with the provided clock (defaults to time.Now if nil).
func NewEvaluationFactory(clock Clock) *EvaluationFactory {
	if clock == nil {
		clock = time.Now
	}
	return &EvaluationFactory{clock: clock}
}

// Create validates rubric membership and score bounds before creating an Evaluation.
func (f *EvaluationFactory) Create(
	id EvaluationID,
	studentID StudentID,
	rubric *Rubric,
	criterionID CriterionID,
	value float64,
	comment string,
) (*Evaluation, error) {
	if !id.Valid() {
		return nil, NewDomainError("evaluation id must be positive")
	}
	if !studentID.Valid() {
		return nil, NewDomainError("student id must be positive")
	}
	if rubric == nil {
		return nil, NewDomainError("rubric is required")
	}

	criterion, err := rubric.Criterion(criterionID)
	if err != nil {
		return nil, err
	}
	score, err := NewScore(value, criterion.MaxScore())
	if err != nil {
		return nil, err
	}

	return &Evaluation{
		id:          id,
		studentID:   studentID,
		criterionID: criterion.ID(),
		score:       score,
		evaluatedAt: f.clock(),
		comment:     strings.TrimSpace(comment),
	}, nil
}
