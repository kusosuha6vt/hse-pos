package console

import (
	"fmt"
	"io"
	"path/filepath"

	"pos/internal/application"
	"pos/internal/domain"
)

type demoScenario struct {
	facade    *application.GradingFacade
	view      *consoleView
	out       io.Writer
	exportDir string
}

func newDemoScenario(facade *application.GradingFacade, view *consoleView, out io.Writer, exportDir string) *demoScenario {
	return &demoScenario{
		facade:    facade,
		view:      view,
		out:       out,
		exportDir: exportDir,
	}
}

func (d *demoScenario) run() error {
	if len(d.facade.Students()) > 0 || len(d.facade.Criteria()) > 0 {
		fmt.Fprintln(d.out, "Demo requires an empty workspace. Restart the application to run the demo.")
		return nil
	}

	fmt.Fprintln(d.out, "=== 1. Students and Rubric ===")
	students, err := d.seedStudents()
	if err != nil {
		return err
	}
	criteria, err := d.seedRubric()
	if err != nil {
		return err
	}
	d.view.printStudents()
	d.view.printRubric()

	fmt.Fprintln(d.out, "\n=== 2. Recording Evaluations ===")
	evaluations, err := d.seedEvaluations(students, criteria)
	if err != nil {
		return err
	}
	d.view.printEvaluations()

	fmt.Fprintln(d.out, "\n=== 3. Domain Invariant Checks ===")
	d.demonstrateInvariants(students, criteria)

	fmt.Fprintln(d.out, "\n=== 4. Correcting an Evaluation ===")
	lastEval := evaluations[len(evaluations)-1]
	if err := d.facade.CorrectEvaluation(lastEval.ID(), 7, "regraded after seminar defense"); err != nil {
		return err
	}
	fmt.Fprintf(d.out, "  Evaluation #%d corrected to 7.0 / 10.0\n", lastEval.ID())
	d.view.printEvaluations()

	fmt.Fprintln(d.out, "\n=== 5. Final Grades (Strategies & HSE Rounding Decorator) ===")
	if err := d.facade.SelectStrategy(1); err != nil {
		return err
	}
	d.facade.SetHSERounding(false)
	if err := d.view.printResults(); err != nil {
		return err
	}

	fmt.Fprintln(d.out)
	d.facade.SetHSERounding(true)
	if err := d.view.printResults(); err != nil {
		return err
	}

	fmt.Fprintln(d.out)
	d.facade.SetHSERounding(false)
	if err := d.facade.SelectStrategy(2); err != nil {
		return err
	}
	if err := d.view.printResults(); err != nil {
		return err
	}

	// Reset to default weighted sum + HSE rounding for export showcase.
	if err := d.facade.SelectStrategy(1); err != nil {
		return err
	}
	d.facade.SetHSERounding(true)

	fmt.Fprintln(d.out, "\n=== 6. Exporting Final Grades (Template Method: CSV & JSON) ===")
	csvPath, err := d.facade.ExportResults("csv", filepath.Join(d.exportDir, "demo-grades.csv"))
	if err != nil {
		return err
	}
	fmt.Fprintf(d.out, "  Exported CSV  -> %s\n", csvPath)

	jsonPath, err := d.facade.ExportResults("json", filepath.Join(d.exportDir, "demo-grades.json"))
	if err != nil {
		return err
	}
	fmt.Fprintf(d.out, "  Exported JSON -> %s\n", jsonPath)

	return nil
}

func (d *demoScenario) seedStudents() ([]*domain.Student, error) {
	specs := []struct {
		name  string
		group string
	}{
		{"Ivan Petrov", "BSE245"},
		{"Anna Smirnova", "BSE245"},
		{"Oleg Kuznetsov", "BSE246"},
	}
	students := make([]*domain.Student, 0, len(specs))
	for _, spec := range specs {
		student, err := d.facade.AddStudent(spec.name, spec.group)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}
	return students, nil
}

func (d *demoScenario) seedRubric() ([]domain.Criterion, error) {
	specs := []struct {
		name     string
		maxScore float64
		weight   float64
	}{
		{"Attended lectures", 10, 0.20},
		{"Kept deadlines", 5, 0.20},
		{"Went to seminars", 10, 0.20},
		{"Did not whine 'why do we need this'", 10, 0.10},
		{"Used AI and understood the code", 10, 0.30},
	}
	criteria := make([]domain.Criterion, 0, len(specs))
	for _, spec := range specs {
		c, err := d.facade.AddCriterion(spec.name, spec.maxScore, spec.weight)
		if err != nil {
			return nil, err
		}
		criteria = append(criteria, c)
	}
	return criteria, nil
}

func (d *demoScenario) seedEvaluations(students []*domain.Student, criteria []domain.Criterion) ([]*domain.Evaluation, error) {
	// Oleg only has 3 of 5 criteria evaluated so WeightedSum vs CompletedCriteria
	// and standard rounding vs HSE rounding (<4 floors down) produce distinct results.
	matrix := []struct {
		studentIdx int
		scores     []float64
		comments   []string
	}{
		{0, []float64{9, 5, 8, 10, 9}, []string{"active", "always on time", "good answers", "", "clean defense"}},
		{1, []float64{10, 4, 10, 5, 8}, []string{"100% attendance", "one late PR", "strong work", "", "solid understanding"}},
		{2, []float64{6, 3, 5}, []string{"missed half", "late twice", "initial seminar score"}},
	}

	var evaluations []*domain.Evaluation
	for _, row := range matrix {
		student := students[row.studentIdx]
		for j, score := range row.scores {
			eval, err := d.facade.Evaluate(student.ID(), criteria[j].ID(), score, row.comments[j])
			if err != nil {
				return nil, err
			}
			evaluations = append(evaluations, eval)
		}
	}
	return evaluations, nil
}

func (d *demoScenario) demonstrateInvariants(students []*domain.Student, criteria []domain.Criterion) {
	lastStudent := students[len(students)-1]
	firstStudent := students[0]
	lastCriterion := criteria[len(criteria)-1]
	firstCriterion := criteria[0]

	d.tryRejected("score 12 out of 10", func() error {
		_, err := d.facade.Evaluate(lastStudent.ID(), lastCriterion.ID(), 12, "")
		return err
	})
	d.tryRejected("negative score -1", func() error {
		_, err := d.facade.Evaluate(lastStudent.ID(), lastCriterion.ID(), -1, "")
		return err
	})
	d.tryRejected("criterion #99 not in rubric", func() error {
		_, err := d.facade.Evaluate(lastStudent.ID(), domain.CriterionID(99), 5, "")
		return err
	})
	d.tryRejected("duplicate evaluation for same student and criterion", func() error {
		_, err := d.facade.Evaluate(firstStudent.ID(), firstCriterion.ID(), 8, "")
		return err
	})
	d.tryRejected("adding criterion exceeding total weight 1.00", func() error {
		_, err := d.facade.AddCriterion("Bonus task", 10, 0.10)
		return err
	})
}

func (d *demoScenario) tryRejected(label string, fn func() error) {
	err := fn()
	if err == nil {
		fmt.Fprintf(d.out, "  [UNEXPECTED] %s: accepted\n", label)
		return
	}
	fmt.Fprintf(d.out, "  [REJECTED] %s -> %v\n", label, err)
}
