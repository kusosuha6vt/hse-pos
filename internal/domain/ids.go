package domain

// StudentID uniquely identifies a Student entity.
type StudentID int

// Valid reports whether the student identifier is positive.
func (id StudentID) Valid() bool {
	return id > 0
}

// CriterionID uniquely identifies a Criterion entity inside a Rubric.
type CriterionID int

// Valid reports whether the criterion identifier is positive.
func (id CriterionID) Valid() bool {
	return id > 0
}

// EvaluationID uniquely identifies an Evaluation entity.
type EvaluationID int

// Valid reports whether the evaluation identifier is positive.
func (id EvaluationID) Valid() bool {
	return id > 0
}
