package checkstylex

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
)

// maxInputSize caps the checkstyle file size to prevent memory exhaustion.
const maxInputSize = 50 << 20 // 50 MB

// Violation represents a single checkstyle error entry.
type Violation struct {
	File     string // path as reported in the checkstyle XML (may be absolute)
	Line     int
	Column   int
	Severity string
	Message  string
	Source   string
}

type xmlCheckstyle struct {
	XMLName xml.Name  `xml:"checkstyle"`
	Files   []xmlFile `xml:"file"`
}

type xmlFile struct {
	Name   string     `xml:"name,attr"`
	Errors []xmlError `xml:"error"`
}

type xmlError struct {
	Line     int    `xml:"line,attr"`
	Column   int    `xml:"column,attr"`
	Severity string `xml:"severity,attr"`
	Message  string `xml:"message,attr"`
	Source   string `xml:"source,attr"`
}

// Parse reads a checkstyle XML from r and returns all violations.
// DOCTYPE declarations are rejected as a defence-in-depth measure.
func Parse(r io.Reader) ([]Violation, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxInputSize))
	if err != nil {
		return nil, fmt.Errorf("read checkstyle: %w", err)
	}

	// First pass: reject DOCTYPE/ENTITY directives.
	// Go's encoding/xml does not resolve external entities, but we reject them
	// proactively to prevent entity-expansion attacks and future regressions.
	pre := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := pre.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse checkstyle XML: %w", err)
		}
		if _, ok := tok.(xml.Directive); ok {
			return nil, fmt.Errorf("parse checkstyle XML: DOCTYPE declarations are not permitted")
		}
	}

	// Second pass: decode into struct.
	var cs xmlCheckstyle
	if err := xml.NewDecoder(bytes.NewReader(data)).Decode(&cs); err != nil {
		return nil, fmt.Errorf("parse checkstyle XML: %w", err)
	}

	// Pre-allocate based on total error count to avoid repeated slice growth.
	total := 0
	for _, f := range cs.Files {
		total += len(f.Errors)
	}
	violations := make([]Violation, 0, total)
	for _, f := range cs.Files {
		for _, e := range f.Errors {
			violations = append(violations, Violation{
				File:     f.Name,
				Line:     e.Line,
				Column:   e.Column,
				Severity: e.Severity,
				Message:  e.Message,
				Source:   e.Source,
			})
		}
	}
	return violations, nil
}
