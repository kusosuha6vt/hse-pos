package domain

import (
	"fmt"
	"math"
)

const minScore = 0.0

// Score is an immutable value object representing a score within a criterion's [0, maxScore] bounds.
type Score struct {
	value    float64
	maxScore float64
}

// NewScore constructs a validated Score value object.
func NewScore(value, maxScore float64) (Score, error) {
	if math.IsNaN(maxScore) || math.IsInf(maxScore, 0) || maxScore <= 0 {
		return Score{}, NewDomainError("max score must be a finite positive number")
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return Score{}, NewDomainError("score must be a finite number")
	}
	if value < minScore || value > maxScore {
		return Score{}, NewDomainError(fmt.Sprintf("score %.2f must be in range [0, %.2f]", value, maxScore))
	}
	if value == 0 {
		value = 0 // normalize -0.0
	}
	return Score{
		value:    value,
		maxScore: maxScore,
	}, nil
}

// Value returns the awarded score.
func (s Score) Value() float64 {
	return s.value
}

// MaxScore returns the upper bound for this score.
func (s Score) MaxScore() float64 {
	return s.maxScore
}

// Ratio returns the normalized achievement in [0, 1].
func (s Score) Ratio() float64 {
	if s.maxScore <= 0 {
		return 0
	}
	return s.value / s.maxScore
}

// IsValid reports whether the Score was properly initialized via NewScore.
func (s Score) IsValid() bool {
	return s.maxScore > 0 &&
		!math.IsNaN(s.value) && !math.IsInf(s.value, 0) &&
		!math.IsNaN(s.maxScore) && !math.IsInf(s.maxScore, 0) &&
		s.value >= minScore && s.value <= s.maxScore
}
