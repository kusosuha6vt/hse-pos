package console

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"pos/internal/application"
	"pos/internal/domain"
)

const (
	// DefaultExportDir is the default directory for exported grade files.
	DefaultExportDir  = "results"
	defaultExportFmt  = "csv"
	defaultExportName = "grades"
)

var errInputEnded = errors.New("input ended")

// App is the primary console adapter (Humble Object): it translates text I/O into GradingFacade calls.
type App struct {
	facade    *application.GradingFacade
	scanner   *bufio.Scanner
	out       io.Writer
	view      *consoleView
	demo      *demoScenario
	exportDir string
}

// NewApp constructs a console App bound to the given reader, writer, and export directory.
func NewApp(facade *application.GradingFacade, in io.Reader, out io.Writer, exportDir string) (*App, error) {
	if facade == nil {
		return nil, domain.NewDomainError("grading facade is required")
	}
	if in == nil {
		return nil, domain.NewDomainError("input reader is required")
	}
	if out == nil {
		return nil, domain.NewDomainError("output writer is required")
	}
	if strings.TrimSpace(exportDir) == "" {
		exportDir = DefaultExportDir
	}

	view := newConsoleView(facade, out)
	return &App{
		facade:    facade,
		scanner:   bufio.NewScanner(in),
		out:       out,
		view:      view,
		demo:      newDemoScenario(facade, view, out, exportDir),
		exportDir: exportDir,
	}, nil
}

// RunDemo executes the end-to-end demonstration scenario non-interactively.
func (a *App) RunDemo() error {
	return a.demo.run()
}

// Run starts the interactive console menu loop until the user exits or EOF is reached.
func (a *App) Run() error {
	fmt.Fprintln(a.out, "POS - Teacher Evaluation of Students")
	for {
		a.printMenu()
		if !a.scanner.Scan() {
			if err := a.scanner.Err(); err != nil {
				return err
			}
			fmt.Fprintln(a.out)
			return nil
		}

		command := strings.TrimSpace(a.scanner.Text())
		done, err := a.dispatch(command)
		if errors.Is(err, errInputEnded) {
			fmt.Fprintln(a.out)
			return nil
		}
		if err != nil {
			fmt.Fprintf(a.out, "Error: %v\n", err)
		}
		if done {
			return nil
		}
	}
}

func (a *App) printMenu() {
	hseStatus := "OFF"
	if a.facade.HSERoundingEnabled() {
		hseStatus = "ON"
	}
	fmt.Fprintln(a.out)
	fmt.Fprintln(a.out, "1  - Add student")
	fmt.Fprintln(a.out, "2  - Show students")
	fmt.Fprintln(a.out, "3  - Remove student")
	fmt.Fprintln(a.out, "4  - Add criterion")
	fmt.Fprintln(a.out, "5  - Show rubric")
	fmt.Fprintln(a.out, "6  - Remove criterion")
	fmt.Fprintln(a.out, "7  - Evaluate student")
	fmt.Fprintln(a.out, "8  - Show evaluations")
	fmt.Fprintln(a.out, "9  - Correct evaluation")
	fmt.Fprintln(a.out, "10 - Cancel evaluation")
	fmt.Fprintln(a.out, "11 - Show final grades")
	fmt.Fprintln(a.out, "12 - Change grading strategy")
	fmt.Fprintf(a.out, "13 - Toggle HSE strict rounding (<4 floors down) [%s]\n", hseStatus)
	fmt.Fprintln(a.out, "14 - Export final grades")
	fmt.Fprintln(a.out, "15 - Run demo scenario")
	fmt.Fprintln(a.out, "0  - Exit")
	fmt.Fprint(a.out, "Choose an action: ")
}

func (a *App) dispatch(command string) (bool, error) {
	switch command {
	case "1":
		return false, a.addStudent()
	case "2":
		a.view.printStudents()
		return false, nil
	case "3":
		return false, a.removeStudent()
	case "4":
		return false, a.addCriterion()
	case "5":
		a.view.printRubric()
		return false, nil
	case "6":
		return false, a.removeCriterion()
	case "7":
		return false, a.evaluateStudent()
	case "8":
		a.view.printEvaluations()
		return false, nil
	case "9":
		return false, a.correctEvaluation()
	case "10":
		return false, a.cancelEvaluation()
	case "11":
		return false, a.view.printResults()
	case "12":
		return false, a.changeStrategy()
	case "13":
		a.toggleHSERounding()
		return false, nil
	case "14":
		return false, a.exportResults()
	case "15":
		return false, a.demo.run()
	case "0":
		fmt.Fprintln(a.out, "Goodbye!")
		return true, nil
	default:
		fmt.Fprintln(a.out, "Unknown command. Enter a number from 0 to 15.")
		return false, nil
	}
}

func (a *App) addStudent() error {
	fullName, err := a.readLine("Full name: ")
	if err != nil {
		return err
	}
	group, err := a.readLine("Group: ")
	if err != nil {
		return err
	}
	student, err := a.facade.AddStudent(fullName, group)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Student added with id #%d\n", student.ID())
	return nil
}

func (a *App) removeStudent() error {
	id, err := a.readInt("Student id: ")
	if err != nil {
		return err
	}
	if err := a.facade.RemoveStudent(domain.StudentID(id)); err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Student and all of their evaluations removed.")
	return nil
}

func (a *App) addCriterion() error {
	name, err := a.readLine("Criterion name: ")
	if err != nil {
		return err
	}
	maxScore, err := a.readFloat("Max score: ")
	if err != nil {
		return err
	}
	weight, err := a.readFloat("Weight (0 < w <= 1, e.g. 0.3): ")
	if err != nil {
		return err
	}
	criterion, err := a.facade.AddCriterion(name, maxScore, weight)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Criterion added with id #%d\n", criterion.ID())
	return nil
}

func (a *App) removeCriterion() error {
	id, err := a.readInt("Criterion id: ")
	if err != nil {
		return err
	}
	if err := a.facade.RemoveCriterion(domain.CriterionID(id)); err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Criterion removed.")
	return nil
}

func (a *App) evaluateStudent() error {
	studentID, err := a.readInt("Student id: ")
	if err != nil {
		return err
	}
	criterionID, err := a.readInt("Criterion id: ")
	if err != nil {
		return err
	}
	score, err := a.readFloat("Score: ")
	if err != nil {
		return err
	}
	comment, err := a.readLine("Comment (optional): ")
	if err != nil {
		return err
	}
	eval, err := a.facade.Evaluate(domain.StudentID(studentID), domain.CriterionID(criterionID), score, comment)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Evaluation saved with id #%d\n", eval.ID())
	return nil
}

func (a *App) correctEvaluation() error {
	evalID, err := a.readInt("Evaluation id: ")
	if err != nil {
		return err
	}
	score, err := a.readFloat("New score: ")
	if err != nil {
		return err
	}
	comment, err := a.readLine("New comment (optional): ")
	if err != nil {
		return err
	}
	if err := a.facade.CorrectEvaluation(domain.EvaluationID(evalID), score, comment); err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Evaluation corrected.")
	return nil
}

func (a *App) cancelEvaluation() error {
	evalID, err := a.readInt("Evaluation id: ")
	if err != nil {
		return err
	}
	if err := a.facade.CancelEvaluation(domain.EvaluationID(evalID)); err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Evaluation canceled.")
	return nil
}

func (a *App) changeStrategy() error {
	names := a.facade.StrategyNames()
	for i, name := range names {
		fmt.Fprintf(a.out, "  %d - %s\n", i+1, name)
	}
	choice, err := a.readInt("Choose a strategy: ")
	if err != nil {
		return err
	}
	if err := a.facade.SelectStrategy(choice); err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Active rule: %s\n", a.facade.CurrentRuleName())
	return nil
}

func (a *App) toggleHSERounding() {
	next := !a.facade.HSERoundingEnabled()
	a.facade.SetHSERounding(next)
	fmt.Fprintf(a.out, "Active rule: %s\n", a.facade.CurrentRuleName())
}

func (a *App) exportResults() error {
	formats := a.facade.ExportFormats()
	fmt.Fprintf(a.out, "Available formats: %s\n", strings.Join(formats, ", "))

	format, err := a.readLine(fmt.Sprintf("Format [%s]: ", defaultExportFmt))
	if err != nil {
		return err
	}
	if format == "" {
		format = defaultExportFmt
	}
	format = strings.ToLower(format)

	defaultName := fmt.Sprintf("%s.%s", defaultExportName, format)
	fileName, err := a.readLine(fmt.Sprintf("File name inside %s/ [%s]: ", a.exportDir, defaultName))
	if err != nil {
		return err
	}
	if fileName == "" {
		fileName = defaultName
	}

	safeName := filepath.Base(fileName)
	if safeName == "." || safeName == ".." || safeName != fileName {
		return domain.NewDomainError("file name must not contain directory separators")
	}

	writtenPath, err := a.facade.ExportResults(format, filepath.Join(a.exportDir, safeName))
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Results exported to %s\n", writtenPath)
	return nil
}

func (a *App) readLine(prompt string) (string, error) {
	fmt.Fprint(a.out, prompt)
	if !a.scanner.Scan() {
		if err := a.scanner.Err(); err != nil {
			return "", err
		}
		return "", errInputEnded
	}
	return strings.TrimSpace(a.scanner.Text()), nil
}

func (a *App) readInt(prompt string) (int, error) {
	raw, err := a.readLine(prompt)
	if err != nil {
		return 0, err
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, domain.NewDomainError("an integer was expected")
	}
	return value, nil
}

func (a *App) readFloat(prompt string) (float64, error) {
	raw, err := a.readLine(prompt)
	if err != nil {
		return 0, err
	}
	normalized := strings.ReplaceAll(raw, ",", ".")
	value, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return 0, domain.NewDomainError("a number was expected")
	}
	return value, nil
}
