package domain

import (
	"fmt"
	"math"
)

// FinalGradeCalculator is a Domain Service that verifies cross-entity consistency and computes a student's FinalGrade.
type FinalGradeCalculator struct{}

// NewFinalGradeCalculator constructs a FinalGradeCalculator domain service.
func NewFinalGradeCalculator() *FinalGradeCalculator {
	return &FinalGradeCalculator{}
}

// Calculate validates that evaluations belong to the student, match rubric criteria without duplicates,
// and delegates final grade calculation to the supplied GradingStrategy.
func (c *FinalGradeCalculator) Calculate(
	student *Student,
	rubric *Rubric,
	evaluations []*Evaluation,
	strategy GradingStrategy,
) (FinalGrade, error) {
	if student == nil {
		return FinalGrade{}, NewDomainError("student is required")
	}
	if rubric == nil {
		return FinalGrade{}, NewDomainError("rubric is required")
	}
	if strategy == nil {
		return FinalGrade{}, NewDomainError("grading strategy is required")
	}
	if err := c.checkConsistency(student, rubric, evaluations); err != nil {
		return FinalGrade{}, err
	}
	return strategy.Calculate(rubric, evaluations)
}

func (c *FinalGradeCalculator) checkConsistency(student *Student, rubric *Rubric, evaluations []*Evaluation) error {
	seenCriteria := make(map[CriterionID]struct{}, len(evaluations))
	for _, eval := range evaluations {
		if eval == nil {
			return NewDomainError("evaluation cannot be nil")
		}
		if eval.StudentID() != student.ID() {
			return NewDomainError(fmt.Sprintf(
				"evaluation %d belongs to student %d, not %d",
				eval.ID(),
				eval.StudentID(),
				student.ID(),
			))
		}
		criterion, err := rubric.Criterion(eval.CriterionID())
		if err != nil {
			return err
		}
		if !eval.Score().IsValid() || math.Abs(eval.Score().MaxScore()-criterion.MaxScore()) > gradeEpsilon {
			return NewDomainError(fmt.Sprintf(
				"evaluation %d score is inconsistent with criterion %d max score",
				eval.ID(),
				criterion.ID(),
			))
		}
		if _, duplicate := seenCriteria[eval.CriterionID()]; duplicate {
			return NewDomainError(fmt.Sprintf(
				"criterion %d is evaluated more than once for student %d",
				eval.CriterionID(),
				student.ID(),
			))
		}
		seenCriteria[eval.CriterionID()] = struct{}{}
	}
	return nil
}
