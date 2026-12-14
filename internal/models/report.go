// Package models defines shared inputs, selections and architecture diagnostics.
package models

// Report accumulates findings and summary counters for a lint run.
type Report struct {
	Violations   []Violation
	Count        int
	WarningCount int
}
