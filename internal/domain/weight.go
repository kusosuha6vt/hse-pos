package domain

import "math"

const (
	minWeight = 0.0
	maxWeight = 1.0
)

// Weight is an immutable value object representing a criterion's contribution in (0, 1].
type Weight struct {
	value float64
}

// NewWeight constructs a validated Weight value object.
func NewWeight(value float64) (Weight, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return Weight{}, NewDomainError("weight must be a finite number")
	}
	if value <= minWeight || value > maxWeight {
		return Weight{}, NewDomainError("weight must be greater than 0 and not greater than 1")
	}
	return Weight{value: value}, nil
}

// Value returns the numeric weight in (0, 1].
func (w Weight) Value() float64 {
	return w.value
}
