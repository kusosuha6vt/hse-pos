// Package bootstrap is the composition root; it is the only package that imports go.uber.org/dig.
package bootstrap

import (
	"io"
	"time"

	"go.uber.org/dig"

	"pos/internal/application"
	"pos/internal/domain"
	"pos/internal/infrastructure/console"
	"pos/internal/infrastructure/export"
	"pos/internal/infrastructure/persistence"
)

// DefaultExportDir is the default directory used for exported grade files.
const DefaultExportDir = console.DefaultExportDir

// Options configures I/O and export paths for the application graph.
type Options struct {
	Input     io.Reader
	Output    io.Writer
	ExportDir string
}

type overrides struct {
	clockProvider     func() domain.Clock
	exportersProvider func() ([]application.ResultExporter, error)
}

// Build assembles the complete Ports & Adapters object graph via the Dig DI container.
func Build(opts Options) (*console.App, error) {
	return build(opts, overrides{})
}

func build(opts Options, ov overrides) (*console.App, error) {
	container := dig.New()

	clockProvider := ov.clockProvider
	if clockProvider == nil {
		clockProvider = func() domain.Clock { return time.Now }
	}

	exportersProvider := ov.exportersProvider
	if exportersProvider == nil {
		exportersProvider = defaultExporters
	}

	providers := []any{
		// Domain clock & services
		clockProvider,
		domain.NewEvaluationFactory,
		domain.NewFinalGradeCalculator,
		defaultStrategies,

		// Secondary adapters bound to domain repository ports
		func() domain.StudentRepository { return persistence.NewInMemoryStudentRepository() },
		func() domain.RubricRepository { return persistence.NewInMemoryRubricRepository() },
		func() domain.EvaluationRepository { return persistence.NewInMemoryEvaluationRepository() },

		// Secondary adapters bound to application exporter port
		exportersProvider,

		// Application facade
		application.NewGradingFacade,

		// Primary console adapter
		func(facade *application.GradingFacade) (*console.App, error) {
			return console.NewApp(facade, opts.Input, opts.Output, opts.ExportDir)
		},
	}

	for _, provider := range providers {
		if err := container.Provide(provider); err != nil {
			return nil, err
		}
	}

	var app *console.App
	if err := container.Invoke(func(resolved *console.App) {
		app = resolved
	}); err != nil {
		return nil, err
	}

	return app, nil
}

func defaultStrategies() []domain.GradingStrategy {
	return []domain.GradingStrategy{
		domain.NewWeightedSumStrategy(),
		domain.NewCompletedCriteriaStrategy(),
	}
}

func defaultExporters() ([]application.ResultExporter, error) {
	csvExporter, err := export.NewFileResultExporter(export.NewCSVFormat())
	if err != nil {
		return nil, err
	}
	jsonExporter, err := export.NewFileResultExporter(export.NewJSONFormat())
	if err != nil {
		return nil, err
	}
	return []application.ResultExporter{csvExporter, jsonExporter}, nil
}
