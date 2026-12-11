package domain

import (
	"fmt"
	"strings"
	"time"
)

// Evaluation is an entity and aggregate root capturing the fact that a student received a score for a criterion.
// It has no exported constructor: all evaluations must be created via EvaluationFactory so rubric invariants hold.
type Evaluation struct {
	id          EvaluationID
	studentID   StudentID
	criterionID CriterionID
	score       Score
	evaluatedAt time.Time
	comment     string
}

// Correct replaces the evaluation's score and comment while preserving criterion identity and range invariants.
func (e *Evaluation) Correct(criterion Criterion, newValue float64, newComment string) error {
	if criterion.ID() != e.criterionID {
		return NewDomainError(fmt.Sprintf(
			"evaluation %d belongs to criterion %d, not %d",
			e.id,
			e.criterionID,
			criterion.ID(),
		))
	}
	newScore, err := NewScore(newValue, criterion.MaxScore())
	if err != nil {
		return err
	}
	e.score = newScore
	e.comment = strings.TrimSpace(newComment)
	return nil
}

// ID returns the evaluation identifier.
func (e *Evaluation) ID() EvaluationID {
	return e.id
}

// StudentID returns the evaluated student's identifier.
func (e *Evaluation) StudentID() StudentID {
	return e.studentID
}

// CriterionID returns the evaluated criterion's identifier.
func (e *Evaluation) CriterionID() CriterionID {
	return e.criterionID
}

// Score returns the awarded Score value object.
func (e *Evaluation) Score() Score {
	return e.score
}

// EvaluatedAt returns the timestamp recorded when the evaluation was created.
func (e *Evaluation) EvaluatedAt() time.Time {
	return e.evaluatedAt
}

// Comment returns the optional teacher comment (empty if omitted).
func (e *Evaluation) Comment() string {
	return e.comment
}

// SameIdentity reports whether two Evaluation entities share the same identifier.
func (e *Evaluation) SameIdentity(other *Evaluation) bool {
	return e != nil && other != nil && e.id == other.id
}

// Clone returns an independent copy of the evaluation entity.
func (e *Evaluation) Clone() *Evaluation {
	if e == nil {
		return nil
	}
	copied := *e
	return &copied
}
