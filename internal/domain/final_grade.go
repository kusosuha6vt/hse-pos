package domain

import "math"

const (
	// MinFinalGrade is the lower bound of the 10-point grading scale.
	MinFinalGrade = 0.0
	// MaxFinalGrade is the upper bound of the 10-point grading scale.
	MaxFinalGrade = 10.0

	gradeEpsilon = 1e-9
)

// FinalGrade is an immutable value object representing a student's calculated grade on a 0..10 scale.
type FinalGrade struct {
	value   float64
	rounded int
}

// NewFinalGrade constructs a FinalGrade with standard arithmetic rounding (5.5 -> 6).
func NewFinalGrade(value float64) (FinalGrade, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return FinalGrade{}, NewDomainError("final grade must be a finite number")
	}
	if value < MinFinalGrade-gradeEpsilon || value > MaxFinalGrade+gradeEpsilon {
		return FinalGrade{}, NewDomainError("final grade must be in range [0, 10]")
	}
	clamped := math.Max(MinFinalGrade, math.Min(MaxFinalGrade, value))
	if clamped == 0 {
		clamped = 0 // normalize -0.0
	}
	return FinalGrade{
		value:   clamped,
		rounded: int(math.Round(clamped)),
	}, nil
}

// WithRounded returns a new immutable FinalGrade keeping the exact value and applying a custom rounded integer grade.
func (g FinalGrade) WithRounded(rounded int) (FinalGrade, error) {
	if rounded < int(MinFinalGrade) || rounded > int(MaxFinalGrade) {
		return FinalGrade{}, NewDomainError("rounded grade must be in range [0, 10]")
	}
	return FinalGrade{
		value:   g.value,
		rounded: rounded,
	}, nil
}

// Value returns the exact grade in [0, 10].
func (g FinalGrade) Value() float64 {
	return g.value
}

// Rounded returns the integer grade in [0, 10].
func (g FinalGrade) Rounded() int {
	return g.rounded
}
