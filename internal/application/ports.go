package application

import (
	"errors"
	"fmt"

	"pos/internal/domain"
)

// ErrExport is the sentinel error matched by export failures.
var ErrExport = errors.New("export error")

// ExportError reports that final results could not be exported by an adapter.
type ExportError struct {
	Message string
	Cause   error
}

// NewExportError wraps an underlying export failure.
func NewExportError(message string, cause error) error {
	return &ExportError{
		Message: message,
		Cause:   cause,
	}
}

func (e *ExportError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *ExportError) Unwrap() error {
	return ErrExport
}

// StudentResult is the read DTO representing a student's calculated final grade.
type StudentResult struct {
	StudentID    domain.StudentID `json:"studentId"`
	FullName     string           `json:"fullName"`
	Group        string           `json:"group"`
	Grade        float64          `json:"grade"`
	RoundedGrade int              `json:"roundedGrade"`
	Rule         string           `json:"rule"`
}

// ResultExporter is a secondary port for exporting calculated final results.
type ResultExporter interface {
	Format() string
	Export(results []StudentResult, targetPath string) (string, error)
}
