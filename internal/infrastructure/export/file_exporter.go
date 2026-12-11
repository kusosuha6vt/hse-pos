package export

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"pos/internal/application"
)

// ExportFormat defines the format-specific steps plugged into FileResultExporter (GoF Behavioral: Template Method).
// Because Go favors composition over inheritance, the invariant file lifecycle lives in FileResultExporter.Export,
// while each format supplies only header, row, and footer rendering.
type ExportFormat interface {
	Format() string
	WriteHeader(w io.Writer) error
	WriteRow(w io.Writer, result application.StudentResult, index int) error
	WriteFooter(w io.Writer) error
}

// FileResultExporter implements application.ResultExporter using a fixed file-export template:
// resolve path -> ensure parent directory -> open buffered file -> write header -> write rows -> write footer -> flush & close.
type FileResultExporter struct {
	format ExportFormat
}

// NewFileResultExporter creates a FileResultExporter for the given ExportFormat steps.
func NewFileResultExporter(format ExportFormat) (*FileResultExporter, error) {
	if format == nil {
		return nil, application.NewExportError("export format is required", nil)
	}
	return &FileResultExporter{format: format}, nil
}

// Format returns the format identifier handled by this exporter (e.g. "csv", "json").
func (e *FileResultExporter) Format() string {
	return e.format.Format()
}

// Export runs the template algorithm and returns the absolute path of the written file.
func (e *FileResultExporter) Export(results []application.StudentResult, targetPath string) (string, error) {
	trimmed := strings.TrimSpace(targetPath)
	if trimmed == "" {
		return "", application.NewExportError("export file path is required", nil)
	}

	absPath, err := filepath.Abs(trimmed)
	if err != nil {
		return "", application.NewExportError(fmt.Sprintf("could not resolve path %q", trimmed), err)
	}

	if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
		return "", application.NewExportError(fmt.Sprintf("could not create directory for %s", absPath), err)
	}

	file, err := os.Create(absPath)
	if err != nil {
		return "", application.NewExportError(fmt.Sprintf("could not create file %s", absPath), err)
	}

	buf := bufio.NewWriter(file)
	writeErr := e.writeAll(buf, results)
	if writeErr == nil {
		writeErr = buf.Flush()
	}
	closeErr := file.Close()

	if writeErr != nil {
		_ = os.Remove(absPath)
		return "", application.NewExportError(fmt.Sprintf("could not write %s", absPath), writeErr)
	}
	if closeErr != nil {
		return "", application.NewExportError(fmt.Sprintf("could not close %s", absPath), closeErr)
	}

	return absPath, nil
}

func (e *FileResultExporter) writeAll(w io.Writer, results []application.StudentResult) error {
	if err := e.format.WriteHeader(w); err != nil {
		return err
	}
	for i, res := range results {
		if err := e.format.WriteRow(w, res, i); err != nil {
			return err
		}
	}
	return e.format.WriteFooter(w)
}
