package console

import (
	"fmt"
	"io"

	"pos/internal/application"
)

type consoleView struct {
	facade *application.GradingFacade
	out    io.Writer
}

func newConsoleView(facade *application.GradingFacade, out io.Writer) *consoleView {
	return &consoleView{
		facade: facade,
		out:    out,
	}
}

func (v *consoleView) printStudents() {
	students := v.facade.Students()
	fmt.Fprintln(v.out, "Students:")
	if len(students) == 0 {
		fmt.Fprintln(v.out, "  (no students yet)")
		return
	}
	for _, s := range students {
		fmt.Fprintf(v.out, "  #%d %s (group %s)\n", s.ID(), s.FullName(), s.Group())
	}
}

func (v *consoleView) printRubric() {
	criteria := v.facade.Criteria()
	fmt.Fprintln(v.out, "Rubric:")
	if len(criteria) == 0 {
		fmt.Fprintln(v.out, "  (no criteria yet)")
	}
	for _, c := range criteria {
		fmt.Fprintf(
			v.out,
			"  #%d %s | max score: %.1f | weight: %.2f\n",
			c.ID(),
			c.Name(),
			c.MaxScore(),
			c.Weight().Value(),
		)
	}
	fmt.Fprintf(v.out, "  Total weight: %.2f / 1.00\n", v.facade.TotalWeight())
}

func (v *consoleView) printEvaluations() {
	evaluations := v.facade.Evaluations()
	fmt.Fprintln(v.out, "Evaluations:")
	if len(evaluations) == 0 {
		fmt.Fprintln(v.out, "  (no evaluations yet)")
		return
	}
	for _, eval := range evaluations {
		studentName := fmt.Sprintf("student#%d", eval.StudentID())
		if student, err := v.facade.Student(eval.StudentID()); err == nil {
			studentName = student.FullName()
		}
		criterionName := fmt.Sprintf("criterion#%d", eval.CriterionID())
		if criterion, err := v.facade.Criterion(eval.CriterionID()); err == nil {
			criterionName = criterion.Name()
		}
		comment := eval.Comment()
		if comment == "" {
			comment = "-"
		}
		fmt.Fprintf(
			v.out,
			"  #%d %s | %s: %.1f / %.1f | %s | %s\n",
			eval.ID(),
			studentName,
			criterionName,
			eval.Score().Value(),
			eval.Score().MaxScore(),
			eval.EvaluatedAt().Format("2006-01-02"),
			comment,
		)
	}
}

func (v *consoleView) printResults() error {
	results, err := v.facade.Results()
	if err != nil {
		return err
	}
	fmt.Fprintf(v.out, "Final grades [%s]:\n", v.facade.CurrentRuleName())
	if len(results) == 0 {
		fmt.Fprintln(v.out, "  (no students yet)")
		return nil
	}
	for _, r := range results {
		fmt.Fprintf(
			v.out,
			"  #%d %s (%s): %.2f -> %d\n",
			r.StudentID,
			r.FullName,
			r.Group,
			r.Grade,
			r.RoundedGrade,
		)
	}
	return nil
}
