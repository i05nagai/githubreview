package checkstyle

import (
	"encoding/xml"
	"fmt"
	"io"
)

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
func Parse(r io.Reader) ([]Violation, error) {
	var cs xmlCheckstyle
	if err := xml.NewDecoder(r).Decode(&cs); err != nil {
		return nil, fmt.Errorf("parse checkstyle XML: %w", err)
	}

	var violations []Violation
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
