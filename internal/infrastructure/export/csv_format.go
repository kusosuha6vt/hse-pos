package export

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"pos/internal/application"
)

// CSVFormat renders final student results as RFC 4180 CSV rows.
type CSVFormat struct{}

// NewCSVFormat creates a CSV export format.
func NewCSVFormat() CSVFormat {
	return CSVFormat{}
}

// Format returns "csv".
func (CSVFormat) Format() string {
	return "csv"
}

// WriteHeader writes the CSV column header row.
func (CSVFormat) WriteHeader(w io.Writer) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"student_id", "full_name", "group", "grade", "rounded_grade", "rule"}); err != nil {
		return err
	}
	cw.Flush()
	return cw.Error()
}

// WriteRow writes a single StudentResult as a properly quoted CSV record.
func (CSVFormat) WriteRow(w io.Writer, result application.StudentResult, _ int) error {
	cw := csv.NewWriter(w)
	record := []string{
		strconv.Itoa(int(result.StudentID)),
		result.FullName,
		result.Group,
		fmt.Sprintf("%.2f", result.Grade),
		strconv.Itoa(result.RoundedGrade),
		result.Rule,
	}
	if err := cw.Write(record); err != nil {
		return err
	}
	cw.Flush()
	return cw.Error()
}

// WriteFooter is a no-op for CSV files.
func (CSVFormat) WriteFooter(io.Writer) error {
	return nil
}
