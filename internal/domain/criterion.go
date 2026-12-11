package domain

import (
	"math"
	"strings"
)

// Criterion is an entity owned by Rubric describing a grading item, its max score, and its weight.
type Criterion struct {
	id       CriterionID
	name     string
	maxScore float64
	weight   Weight
}

// newCriterion is package-private so criteria can only be created through the Rubric aggregate root.
func newCriterion(id CriterionID, name string, maxScore float64, weight Weight) (Criterion, error) {
	if !id.Valid() {
		return Criterion{}, NewDomainError("criterion id must be positive")
	}
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		return Criterion{}, NewDomainError("criterion name is required")
	}
	if math.IsNaN(maxScore) || math.IsInf(maxScore, 0) || maxScore <= 0 {
		return Criterion{}, NewDomainError("max score must be a finite positive number")
	}
	return Criterion{
		id:       id,
		name:     trimmedName,
		maxScore: maxScore,
		weight:   weight,
	}, nil
}

// ID returns the criterion identifier within the rubric.
func (c Criterion) ID() CriterionID {
	return c.id
}

// Name returns the criterion name.
func (c Criterion) Name() string {
	return c.name
}

// MaxScore returns the upper score bound for this criterion.
func (c Criterion) MaxScore() float64 {
	return c.maxScore
}

// Weight returns the criterion's contribution weight.
func (c Criterion) Weight() Weight {
	return c.weight
}

// SameIdentity reports whether two criteria share the same identifier.
func (c Criterion) SameIdentity(other Criterion) bool {
	return c.id.Valid() && c.id == other.id
}
