package application

import (
	"fmt"
	"strings"

	"pos/internal/domain"
)

// GradingFacade (GoF Structural: Facade) is the single application entry point for primary adapters such as the CLI.
// It coordinates repositories, EvaluationFactory, FinalGradeCalculator, GradingStrategy (+ optional Decorator),
// and ResultExporter adapters so use-case orchestration does not leak into the UI.
type GradingFacade struct {
	students        domain.StudentRepository
	rubric          domain.RubricRepository
	evaluations     domain.EvaluationRepository
	factory         *domain.EvaluationFactory
	calculator      *domain.FinalGradeCalculator
	strategies      []domain.GradingStrategy
	exporters       []ResultExporter
	currentStrategy domain.GradingStrategy
	hseRounding     bool
}

// NewGradingFacade creates a validated GradingFacade with all required ports and domain services.
func NewGradingFacade(
	students domain.StudentRepository,
	rubric domain.RubricRepository,
	evaluations domain.EvaluationRepository,
	factory *domain.EvaluationFactory,
	calculator *domain.FinalGradeCalculator,
	strategies []domain.GradingStrategy,
	exporters []ResultExporter,
) (*GradingFacade, error) {
	if students == nil {
		return nil, domain.NewDomainError("student repository is required")
	}
	if rubric == nil {
		return nil, domain.NewDomainError("rubric repository is required")
	}
	if evaluations == nil {
		return nil, domain.NewDomainError("evaluation repository is required")
	}
	if factory == nil {
		return nil, domain.NewDomainError("evaluation factory is required")
	}
	if calculator == nil {
		return nil, domain.NewDomainError("final grade calculator is required")
	}
	if len(strategies) == 0 {
		return nil, domain.NewDomainError("at least one grading strategy is required")
	}
	for _, s := range strategies {
		if s == nil {
			return nil, domain.NewDomainError("grading strategy cannot be nil")
		}
	}
	for _, e := range exporters {
		if e == nil {
			return nil, domain.NewDomainError("result exporter cannot be nil")
		}
	}

	copiedStrategies := make([]domain.GradingStrategy, len(strategies))
	copy(copiedStrategies, strategies)

	copiedExporters := make([]ResultExporter, len(exporters))
	copy(copiedExporters, exporters)

	return &GradingFacade{
		students:        students,
		rubric:          rubric,
		evaluations:     evaluations,
		factory:         factory,
		calculator:      calculator,
		strategies:      copiedStrategies,
		exporters:       copiedExporters,
		currentStrategy: copiedStrategies[0],
	}, nil
}

// AddStudent validates and stores a new student.
func (f *GradingFacade) AddStudent(fullName, group string) (*domain.Student, error) {
	student, err := domain.NewStudent(f.students.NextID(), fullName, group)
	if err != nil {
		return nil, err
	}
	f.students.Save(student)
	return student, nil
}

// Students returns all registered students in insertion order.
func (f *GradingFacade) Students() []*domain.Student {
	return f.students.FindAll()
}

// Student finds a student by ID or returns a DomainError.
func (f *GradingFacade) Student(id domain.StudentID) (*domain.Student, error) {
	student, ok := f.students.FindByID(id)
	if !ok {
		return nil, domain.NewDomainError(fmt.Sprintf("student %d not found", id))
	}
	return student, nil
}

// RemoveStudent deletes a student along with all of their evaluations to preserve consistency.
func (f *GradingFacade) RemoveStudent(id domain.StudentID) error {
	student, err := f.Student(id)
	if err != nil {
		return err
	}
	for _, eval := range f.evaluations.FindByStudent(student.ID()) {
		f.evaluations.Delete(eval.ID())
	}
	f.students.Delete(student.ID())
	return nil
}

// AddCriterion adds a new criterion to the course rubric.
func (f *GradingFacade) AddCriterion(name string, maxScore, weight float64) (domain.Criterion, error) {
	rubric := f.rubric.Get()
	criterion, err := rubric.AddCriterion(name, maxScore, weight)
	if err != nil {
		return domain.Criterion{}, err
	}
	f.rubric.Save(rubric)
	return criterion, nil
}

// Criteria returns all criteria currently in the rubric.
func (f *GradingFacade) Criteria() []domain.Criterion {
	return f.rubric.Get().Criteria()
}

// Criterion looks up a rubric criterion by ID.
func (f *GradingFacade) Criterion(id domain.CriterionID) (domain.Criterion, error) {
	return f.rubric.Get().Criterion(id)
}

// TotalWeight returns the sum of weights of all rubric criteria.
func (f *GradingFacade) TotalWeight() float64 {
	return f.rubric.Get().TotalWeight()
}

// RemoveCriterion deletes a criterion only if no evaluations currently reference it.
func (f *GradingFacade) RemoveCriterion(id domain.CriterionID) error {
	rubric := f.rubric.Get()
	if _, err := rubric.Criterion(id); err != nil {
		return err
	}
	for _, eval := range f.evaluations.FindAll() {
		if eval.CriterionID() == id {
			return domain.NewDomainError(fmt.Sprintf(
				"criterion %d already has evaluations; cancel them first",
				id,
			))
		}
	}
	if err := rubric.RemoveCriterion(id); err != nil {
		return err
	}
	f.rubric.Save(rubric)
	return nil
}

// Evaluate records a new evaluation for a student and rubric criterion.
// Duplicate evaluations for the same (student, criterion) pair are rejected.
func (f *GradingFacade) Evaluate(
	studentID domain.StudentID,
	criterionID domain.CriterionID,
	score float64,
	comment string,
) (*domain.Evaluation, error) {
	student, err := f.Student(studentID)
	if err != nil {
		return nil, err
	}
	for _, existing := range f.evaluations.FindByStudent(student.ID()) {
		if existing.CriterionID() == criterionID {
			return nil, domain.NewDomainError(fmt.Sprintf(
				"student %d already has evaluation %d for criterion %d; correct it instead",
				student.ID(),
				existing.ID(),
				criterionID,
			))
		}
	}

	eval, err := f.factory.Create(
		f.evaluations.NextID(),
		student.ID(),
		f.rubric.Get(),
		criterionID,
		score,
		comment,
	)
	if err != nil {
		return nil, err
	}
	f.evaluations.Save(eval)
	return eval, nil
}

// Evaluations returns all recorded evaluations.
func (f *GradingFacade) Evaluations() []*domain.Evaluation {
	return f.evaluations.FindAll()
}

// StudentEvaluations returns all evaluations belonging to the specified student.
func (f *GradingFacade) StudentEvaluations(studentID domain.StudentID) ([]*domain.Evaluation, error) {
	student, err := f.Student(studentID)
	if err != nil {
		return nil, err
	}
	return f.evaluations.FindByStudent(student.ID()), nil
}

// CorrectEvaluation updates an existing evaluation's score and comment using the criterion's max score invariant.
func (f *GradingFacade) CorrectEvaluation(id domain.EvaluationID, newScore float64, newComment string) error {
	eval, err := f.findEvaluation(id)
	if err != nil {
		return err
	}
	criterion, err := f.Criterion(eval.CriterionID())
	if err != nil {
		return err
	}
	if err := eval.Correct(criterion, newScore, newComment); err != nil {
		return err
	}
	f.evaluations.Save(eval)
	return nil
}

// CancelEvaluation deletes an evaluation by ID.
func (f *GradingFacade) CancelEvaluation(id domain.EvaluationID) error {
	eval, err := f.findEvaluation(id)
	if err != nil {
		return err
	}
	f.evaluations.Delete(eval.ID())
	return nil
}

// Results calculates up-to-date final grades for all students using the active strategy (and optional decorator).
func (f *GradingFacade) Results() ([]StudentResult, error) {
	rubric := f.rubric.Get()
	strategy, err := f.activeStrategy()
	if err != nil {
		return nil, err
	}

	students := f.students.FindAll()
	results := make([]StudentResult, 0, len(students))
	for _, student := range students {
		grade, err := f.calculator.Calculate(
			student,
			rubric,
			f.evaluations.FindByStudent(student.ID()),
			strategy,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, StudentResult{
			StudentID:    student.ID(),
			FullName:     student.FullName(),
			Group:        student.Group(),
			Grade:        grade.Value(),
			RoundedGrade: grade.Rounded(),
			Rule:         strategy.Name(),
		})
	}
	return results, nil
}

// StrategyNames returns the names of all registered base grading strategies.
func (f *GradingFacade) StrategyNames() []string {
	names := make([]string, len(f.strategies))
	for i, s := range f.strategies {
		names[i] = s.Name()
	}
	return names
}

// CurrentRuleName returns the full name of the active grading strategy including any active decorator.
func (f *GradingFacade) CurrentRuleName() string {
	strategy, err := f.activeStrategy()
	if err != nil {
		return f.currentStrategy.Name()
	}
	return strategy.Name()
}

// SelectStrategy switches the active base grading strategy using a 1-based menu index.
func (f *GradingFacade) SelectStrategy(number int) error {
	if number < 1 || number > len(f.strategies) {
		return domain.NewDomainError(fmt.Sprintf("unknown grading strategy: %d", number))
	}
	f.currentStrategy = f.strategies[number-1]
	return nil
}

// HSERoundingEnabled reports whether the HSE strict rounding decorator (<4 floors down) is active.
func (f *GradingFacade) HSERoundingEnabled() bool {
	return f.hseRounding
}

// SetHSERounding enables or disables wrapping the active strategy with HSERoundingDecorator.
func (f *GradingFacade) SetHSERounding(enabled bool) {
	f.hseRounding = enabled
}

// ExportFormats returns the identifiers of all registered export adapters.
func (f *GradingFacade) ExportFormats() []string {
	formats := make([]string, len(f.exporters))
	for i, e := range f.exporters {
		formats[i] = e.Format()
	}
	return formats
}

// ExportResults computes current final grades and exports them via the adapter matching format.
func (f *GradingFacade) ExportResults(format, targetPath string) (string, error) {
	trimmedFormat := strings.TrimSpace(format)
	var selected ResultExporter
	for _, exporter := range f.exporters {
		if strings.EqualFold(exporter.Format(), trimmedFormat) {
			selected = exporter
			break
		}
	}
	if selected == nil {
		return "", domain.NewDomainError(fmt.Sprintf("unknown export format: %q", trimmedFormat))
	}

	results, err := f.Results()
	if err != nil {
		return "", err
	}
	return selected.Export(results, targetPath)
}

func (f *GradingFacade) activeStrategy() (domain.GradingStrategy, error) {
	if !f.hseRounding {
		return f.currentStrategy, nil
	}
	return domain.NewHSERoundingDecorator(f.currentStrategy)
}

func (f *GradingFacade) findEvaluation(id domain.EvaluationID) (*domain.Evaluation, error) {
	eval, ok := f.evaluations.FindByID(id)
	if !ok {
		return nil, domain.NewDomainError(fmt.Sprintf("evaluation %d not found", id))
	}
	return eval, nil
}
