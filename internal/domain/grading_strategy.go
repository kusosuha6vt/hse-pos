package domain

// GradingStrategy (GoF Behavioral: Strategy) defines an interchangeable rule for computing a student's FinalGrade.
type GradingStrategy interface {
	Name() string
	Calculate(rubric *Rubric, evaluations []*Evaluation) (FinalGrade, error)
}

// WeightedSumStrategy computes the accumulated 10-point grade where unevaluated criteria contribute 0.
type WeightedSumStrategy struct{}

// NewWeightedSumStrategy creates a WeightedSumStrategy.
func NewWeightedSumStrategy() *WeightedSumStrategy {
	return &WeightedSumStrategy{}
}

// Name returns the human-readable rule name.
func (s *WeightedSumStrategy) Name() string {
	return "Weighted sum (missing criteria count as 0)"
}

// Calculate computes 10 * sum(weight_i * score_i / maxScore_i).
func (s *WeightedSumStrategy) Calculate(rubric *Rubric, evaluations []*Evaluation) (FinalGrade, error) {
	var weightedSum float64
	for _, eval := range evaluations {
		criterion, err := rubric.Criterion(eval.CriterionID())
		if err != nil {
			return FinalGrade{}, err
		}
		weightedSum += criterion.Weight().Value() * eval.Score().Ratio()
	}
	return NewFinalGrade(weightedSum * MaxFinalGrade)
}

// CompletedCriteriaStrategy computes current progress normalized over evaluated criteria only.
type CompletedCriteriaStrategy struct{}

// NewCompletedCriteriaStrategy creates a CompletedCriteriaStrategy.
func NewCompletedCriteriaStrategy() *CompletedCriteriaStrategy {
	return &CompletedCriteriaStrategy{}
}

// Name returns the human-readable rule name.
func (s *CompletedCriteriaStrategy) Name() string {
	return "Current grade (evaluated criteria only)"
}

// Calculate computes 10 * sum(weight_i * ratio_i) / sum(weight_i) across evaluated criteria.
func (s *CompletedCriteriaStrategy) Calculate(rubric *Rubric, evaluations []*Evaluation) (FinalGrade, error) {
	var weightedSum float64
	var usedWeight float64
	for _, eval := range evaluations {
		criterion, err := rubric.Criterion(eval.CriterionID())
		if err != nil {
			return FinalGrade{}, err
		}
		weight := criterion.Weight().Value()
		weightedSum += weight * eval.Score().Ratio()
		usedWeight += weight
	}
	if usedWeight == 0 {
		return NewFinalGrade(0)
	}
	return NewFinalGrade((weightedSum / usedWeight) * MaxFinalGrade)
}
