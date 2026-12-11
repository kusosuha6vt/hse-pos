package domain

import (
	"fmt"
	"strings"
)

const (
	// MaxTotalWeight is the maximum allowed sum of criterion weights in a rubric.
	MaxTotalWeight = 1.0

	weightEpsilon = 1e-9
)

// Rubric is the aggregate root managing the course's grading criteria and their weight invariants.
type Rubric struct {
	criteria []Criterion
	byID     map[CriterionID]int
	lastID   CriterionID
}

// NewRubric creates an empty Rubric aggregate.
func NewRubric() *Rubric {
	return &Rubric{
		byID: make(map[CriterionID]int),
	}
}

// AddCriterion validates invariants and appends a new criterion to the rubric.
func (r *Rubric) AddCriterion(name string, maxScore, weight float64) (Criterion, error) {
	w, err := NewWeight(weight)
	if err != nil {
		return Criterion{}, err
	}
	if r.TotalWeight()+w.Value() > MaxTotalWeight+weightEpsilon {
		return Criterion{}, NewDomainError(fmt.Sprintf(
			"total weight of rubric cannot exceed %.2f (current %.2f + %.2f)",
			MaxTotalWeight,
			r.TotalWeight(),
			w.Value(),
		))
	}

	nextID := r.lastID + 1
	criterion, err := newCriterion(nextID, name, maxScore, w)
	if err != nil {
		return Criterion{}, err
	}
	if err := r.ensureUniqueName(criterion.Name()); err != nil {
		return Criterion{}, err
	}

	r.lastID = nextID
	r.byID[criterion.ID()] = len(r.criteria)
	r.criteria = append(r.criteria, criterion)
	return criterion, nil
}

// RemoveCriterion deletes a criterion from the rubric by ID.
func (r *Rubric) RemoveCriterion(id CriterionID) error {
	idx, ok := r.byID[id]
	if !ok {
		return NewDomainError(fmt.Sprintf("criterion %d is not in the rubric", id))
	}
	r.criteria = append(r.criteria[:idx], r.criteria[idx+1:]...)
	r.rebuildIndex()
	return nil
}

// Criterion looks up a criterion by ID or returns a DomainError if absent.
func (r *Rubric) Criterion(id CriterionID) (Criterion, error) {
	idx, ok := r.byID[id]
	if !ok {
		return Criterion{}, NewDomainError(fmt.Sprintf("criterion %d is not in the rubric", id))
	}
	return r.criteria[idx], nil
}

// Contains reports whether a criterion with the given ID belongs to the rubric.
func (r *Rubric) Contains(id CriterionID) bool {
	_, ok := r.byID[id]
	return ok
}

// Criteria returns a copy of all criteria in insertion order.
func (r *Rubric) Criteria() []Criterion {
	out := make([]Criterion, len(r.criteria))
	copy(out, r.criteria)
	return out
}

// TotalWeight returns the sum of weights of all criteria currently in the rubric.
func (r *Rubric) TotalWeight() float64 {
	var total float64
	for _, c := range r.criteria {
		total += c.Weight().Value()
	}
	return total
}

// Clone returns a deep copy of the Rubric aggregate.
func (r *Rubric) Clone() *Rubric {
	if r == nil {
		return nil
	}
	copied := &Rubric{
		criteria: make([]Criterion, len(r.criteria)),
		byID:     make(map[CriterionID]int, len(r.byID)),
		lastID:   r.lastID,
	}
	copy(copied.criteria, r.criteria)
	for k, v := range r.byID {
		copied.byID[k] = v
	}
	return copied
}

func (r *Rubric) ensureUniqueName(name string) error {
	for _, existing := range r.criteria {
		if strings.EqualFold(existing.Name(), name) {
			return NewDomainError(fmt.Sprintf("criterion %q already exists in the rubric", name))
		}
	}
	return nil
}

func (r *Rubric) rebuildIndex() {
	r.byID = make(map[CriterionID]int, len(r.criteria))
	for i, c := range r.criteria {
		r.byID[c.ID()] = i
	}
}
