package export

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"

	"pos/internal/application"
	"pos/internal/domain"
)

type jsonResultRow struct {
	StudentID    domain.StudentID `json:"studentId"`
	FullName     string           `json:"fullName"`
	Group        string           `json:"group"`
	Grade        float64          `json:"grade"`
	RoundedGrade int              `json:"roundedGrade"`
	Rule         string           `json:"rule"`
}

// JSONFormat renders final student results as a pretty-printed JSON array.
type JSONFormat struct{}

// NewJSONFormat creates a JSON export format.
func NewJSONFormat() JSONFormat {
	return JSONFormat{}
}

// Format returns "json".
func (JSONFormat) Format() string {
	return "json"
}

// WriteHeader opens the JSON array.
func (JSONFormat) WriteHeader(w io.Writer) error {
	_, err := io.WriteString(w, "[\n")
	return err
}

// WriteRow writes a single JSON object element inside the array.
func (JSONFormat) WriteRow(w io.Writer, result application.StudentResult, index int) error {
	if index > 0 {
		if _, err := io.WriteString(w, ",\n"); err != nil {
			return err
		}
	}
	row := jsonResultRow{
		StudentID:    result.StudentID,
		FullName:     result.FullName,
		Group:        result.Group,
		Grade:        math.Round(result.Grade*100) / 100,
		RoundedGrade: result.RoundedGrade,
		Rule:         result.Rule,
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(row); err != nil {
		return err
	}
	encoded := bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
	_, err := fmt.Fprintf(w, "  %s", encoded)
	return err
}

// WriteFooter closes the JSON array.
func (JSONFormat) WriteFooter(w io.Writer) error {
	_, err := io.WriteString(w, "\n]\n")
	return err
}
