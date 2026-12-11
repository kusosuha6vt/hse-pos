package domain

import "math"

const hsePassingThreshold = 4.0

// HSERoundingDecorator (GoF Structural: Decorator) wraps any GradingStrategy to apply HSE's strict rounding rule:
// grades strictly below 4.0 are rounded down (e.g. 3.85 -> 3), while grades >= 4.0 keep standard arithmetic rounding.
type HSERoundingDecorator struct {
	inner GradingStrategy
}

// NewHSERoundingDecorator wraps the given GradingStrategy with HSE strict rounding.
func NewHSERoundingDecorator(inner GradingStrategy) (*HSERoundingDecorator, error) {
	if inner == nil {
		return nil, NewDomainError("inner grading strategy is required")
	}
	return &HSERoundingDecorator{inner: inner}, nil
}

// Name describes the wrapped strategy together with the rounding modifier.
func (d *HSERoundingDecorator) Name() string {
	return d.inner.Name() + " + HSE rounding (<4 floors down)"
}

// Calculate delegates to the wrapped strategy and floors failing grades below 4.0.
func (d *HSERoundingDecorator) Calculate(rubric *Rubric, evaluations []*Evaluation) (FinalGrade, error) {
	grade, err := d.inner.Calculate(rubric, evaluations)
	if err != nil {
		return FinalGrade{}, err
	}
	if grade.Value() < hsePassingThreshold-gradeEpsilon {
		return grade.WithRounded(int(math.Floor(grade.Value() + gradeEpsilon)))
	}
	return grade, nil
}
